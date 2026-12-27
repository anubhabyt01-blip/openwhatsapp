package rabbitmq_producer

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	producer_interfaces "github.com/evolution-foundation/evolution-go/pkg/events/interfaces"
	logger_wrapper "github.com/evolution-foundation/evolution-go/pkg/logger"
	"github.com/gomessguii/logger"
	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitMQProducer struct {
	conn               *amqp.Connection
	amqpGlobalEnabled  bool
	amqpGlobalEvents   []string
	amqpSpecificEvents []string
	connStr            string
	maxRetries         int
	loggerWrapper      *logger_wrapper.LoggerManager
}

func NewRabbitMQProducer(
	conn *amqp.Connection,
	amqpGlobalEnabled bool,
	amqpGlobalEvents []string,
	amqpSpecificEvents []string,
	connStr string,
	loggerWrapper *logger_wrapper.LoggerManager,
) producer_interfaces.Producer {
	producer := &rabbitMQProducer{
		conn:               conn,
		amqpGlobalEnabled:  amqpGlobalEnabled,
		amqpGlobalEvents:   amqpGlobalEvents,
		amqpSpecificEvents: amqpSpecificEvents,
		connStr:            connStr,
		maxRetries:         3,
		loggerWrapper:      loggerWrapper,
	}

	return producer
}

// maskConnectionString masks sensitive information in the connection string for logging
func (p *rabbitMQProducer) maskConnectionString(connStr string) string {
	if connStr == "" {
		return "empty"
	}

	parsedURL, err := url.Parse(connStr)
	if err != nil {
		return "invalid-url"
	}

	// Mask password if present
	if parsedURL.User != nil {
		if _, hasPassword := parsedURL.User.Password(); hasPassword {
			parsedURL.User = url.UserPassword(parsedURL.User.Username(), "***")
		}
	}

	return parsedURL.String()
}

// handleConnectionClose monitors connection close events and logs them
func (p *rabbitMQProducer) handleConnectionClose() {
	if p.conn == nil {
		return
	}

	closeChan := make(chan *amqp.Error)
	p.conn.NotifyClose(closeChan)

	closeErr := <-closeChan
	if closeErr != nil {
		logger.LogWarn("RabbitMQ connection closed unexpectedly: %v", closeErr)
		logger.LogInfo("Connection will be re-established on next message send")
	} else {
		logger.LogInfo("RabbitMQ connection closed gracefully")
	}
}

func (p *rabbitMQProducer) reconnect() error {
	if p.connStr == "" {
		return fmt.Errorf("connection string is empty - RabbitMQ URL not configured")
	}

	logger.LogInfo("Starting RabbitMQ reconnection process with URL: %s", p.maskConnectionString(p.connStr))

	var err error
	for i := 0; i < 3; i++ {
		logger.LogInfo("Attempting to reconnect to RabbitMQ (attempt %d/3)", i+1)

		// Create connection with heartbeat to prevent timeouts
		config := amqp.Config{
			Heartbeat: 30 * time.Second, // Send heartbeat every 30 seconds
			Locale:    "en_US",
		}

		p.conn, err = amqp.DialConfig(p.connStr, config)
		if err == nil {
			logger.LogInfo("Successfully reconnected to RabbitMQ with a 30s heartbeat")

			// Set up connection close notification
			go p.handleConnectionClose()
			return nil
		}

		logger.LogError("Reconnection attempt %d/3 failed: %v", i+1, err)
		if i < 2 { // Don't sleep on the last attempt
			time.Sleep(time.Second * 2)
		}
	}
	return fmt.Errorf("failed to reconnect after 3 attempts: %v", err)
}

func (p *rabbitMQProducer) ensureConnection() error {
	if p.conn == nil || p.conn.IsClosed() {
		return p.reconnect()
	}
	return nil
}

func (p *rabbitMQProducer) publishWithRetry(
	channel *amqp.Channel,
	queueName string,
	payload []byte,
	userID string,
) error {
	var err error
	for i := 0; i < p.maxRetries; i++ {
		err = channel.Publish(
			"",        // exchange
			queueName, // routing key
			false,     // mandatory
			false,     // immediate
			amqp.Publishing{
				ContentType:  "application/json",
				Body:         payload,
				DeliveryMode: amqp.Persistent, // Ensure message persistence
			})

		if err == nil {
			return nil
		}

		logger.LogWarn("[%s] Failed to publish message (attempt %d/%d): %v",
			userID, i+1, p.maxRetries, err)

		// If the error is a connection error, try to reconnect
		if err.Error() == "Exception (504) Reason: \"channel/connection is not open\"" {
			if err := p.ensureConnection(); err != nil {
				continue
			}

			// Create a new channel after reconnecting
			channel, err = p.conn.Channel()
			if err != nil {
				continue
			}
		}

		time.Sleep(time.Second * time.Duration(i+1))
	}
	return err
}

func (p *rabbitMQProducer) Produce(
	queueName string,
	payload []byte,
	rabbitmqEnable string,
	userID string,
) error {
	p.loggerWrapper.GetLogger(userID).LogInfo("[%s] RabbitMQ Producer - Starting produce for queue: %s", userID, queueName)

	if p.connStr == "" {
		return fmt.Errorf("RabbitMQ connection string is empty - check AMQP_URL configuration")
	}

	if err := p.ensureConnection(); err != nil {
		p.loggerWrapper.GetLogger(userID).LogError("[%s] Failed to ensure RabbitMQ connection: %v", userID, err)
		return fmt.Errorf("failed to ensure connection: %v", err)
	}

	channel, err := p.conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %v", err)
	}
	defer channel.Close()

	// Configure publisher confirms
	if err := channel.Confirm(false); err != nil {
		return fmt.Errorf("failed to configure channel confirms: %v", err)
	}

	args := amqp.Table{
		"x-queue-type": "quorum",
		"x-ha-policy":  "all", // High availability
	}

	if rabbitmqEnable == "global" || rabbitmqEnable == "enabled" {
		_, err = channel.QueueDeclare(
			queueName, // name
			true,      // durable
			false,     // delete when unused
			false,     // exclusive
			false,     // no-wait
			args,      // arguments
		)
		if err != nil {
			return fmt.Errorf("failed to declare queue %s: %v", queueName, err)
		}

		err = p.publishWithRetry(channel, queueName, payload, userID)
		if err != nil {
			return fmt.Errorf("failed to publish message after all attempts: %v", err)
		}

		p.loggerWrapper.GetLogger(userID).LogInfo("[%s] Message successfully published to queue: %s", userID, queueName)
	}

	return nil
}

// CreateGlobalQueues creates all global queues during application startup
func (p *rabbitMQProducer) CreateGlobalQueues() error {
	if !p.amqpGlobalEnabled {
		return nil
	}

	p.loggerWrapper.GetLogger("system").LogInfo("Creating global queues for enabled events")

	if err := p.ensureConnection(); err != nil {
		return fmt.Errorf("failed to ensure connection: %v", err)
	}

	channel, err := p.conn.Channel()
	if err != nil {
		return fmt.Errorf("failed to open channel: %v", err)
	}
	defer channel.Close()

	args := amqp.Table{
		"x-queue-type": "quorum",
		"x-ha-policy":  "all", // High availability
	}

	createdQueues := 0

	// AMQP_SPECIFIC_EVENTS takes priority over AMQP_GLOBAL_EVENTS
	if len(p.amqpSpecificEvents) > 0 {
		p.loggerWrapper.GetLogger("system").LogInfo("Using AMQP_SPECIFIC_EVENTS (priority over AMQP_GLOBAL_EVENTS)")

		// Create direct queues for specific events
		for _, eventName := range p.amqpSpecificEvents {
			queueName := strings.ToLower(eventName)

			_, err = channel.QueueDeclare(
				queueName, // name
				true,      // durable
				false,     // delete when unused
				false,     // exclusive
				false,     // no-wait
				args,      // arguments
			)
			if err != nil {
				p.loggerWrapper.GetLogger("system").LogError("Failed to create specific queue %s: %v", queueName, err)
				return fmt.Errorf("failed to create specific queue %s: %v", queueName, err)
			}
			p.loggerWrapper.GetLogger("system").LogInfo("Specific queue created: %s", queueName)
			createdQueues++
		}
	} else {
		p.loggerWrapper.GetLogger("system").LogInfo("Using AMQP_GLOBAL_EVENTS (fallback mode)")

		// Map global events to the original events that need queues (legacy mode)
		eventMap := map[string][]string{
			"MESSAGE":       {"message"},
			"SEND_MESSAGE":  {"sendmessage"},
			"READ_RECEIPT":  {"receipt"},
			"PRESENCE":      {"presence"},
			"HISTORY_SYNC":  {"historysync"},
			"CHAT_PRESENCE": {"chatpresence", "archive"},
			"CALL":          {"calloffer", "callaccept", "callterminate", "calloffernotice", "callrelaylatency"},
			"CONNECTION":    {"connected", "pairsuccess", "temporaryban", "loggedout", "connectfailure", "disconnected"},
			"LABEL":         {"labeledit", "labelassociationchat", "labelassociationmessage"},
			"CONTACT":       {"contact", "pushname"},
			"GROUP":         {"groupinfo", "joinedgroup"},
			"NEWSLETTER":    {"newsletterjoin", "newsletterleave"},
			"QRCODE":        {"qrcode", "qrtimeout", "qrsuccess"},
		}

		for _, globalEvent := range p.amqpGlobalEvents {
			if queueNames, exists := eventMap[globalEvent]; exists {
				for _, queueName := range queueNames {
					_, err = channel.QueueDeclare(
						queueName, // name
						true,      // durable
						false,     // delete when unused
						false,     // exclusive
						false,     // no-wait
						args,      // arguments
					)
					if err != nil {
						p.loggerWrapper.GetLogger("system").LogError("Failed to create global queue %s: %v", queueName, err)
						return fmt.Errorf("failed to create global queue %s: %v", queueName, err)
					}
					p.loggerWrapper.GetLogger("system").LogInfo("Global queue created: %s", queueName)
					createdQueues++
				}
			}
		}
	}

	p.loggerWrapper.GetLogger("system").LogInfo("Successfully created %d global queues", createdQueues)
	return nil
}
