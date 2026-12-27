# Contributing

A guide to contributing to Evolution GO.

## Contents

- [How to Contribute](#how-to-contribute)
- [Code of Conduct](#code-of-conduct)
- [Reporting Bugs](#reporting-bugs)
- [Suggesting Features](#suggesting-features)
- [Pull Requests](#pull-requests)
- [Code Standards](#code-standards)
- [Review Process](#review-process)

---

## How to Contribute

Contributions are welcome! You can help by:

- Reporting bugs
- Suggesting new features
- Improving documentation
- Fixing bugs
- Implementing features

---

## Code of Conduct

- Be respectful and professional
- Accept constructive feedback
- Focus on what is best for the community
- Show empathy toward other members

---

## Reporting Bugs

### Before Reporting

1. Check whether the bug has already been reported in [Issues](https://git.evoai.app/Evolution/evolution-go/issues)
2. Test with the latest version
3. Gather information such as logs, Go version, and operating system

### Bug Report Template

```markdown
**Bug Description**
A clear and concise description of the bug.

**Steps to Reproduce**
1. Do X
2. Run Y
3. See error Z

**Expected Behavior**
What should happen.

**Actual Behavior**
What is happening.

**Screenshots/Logs**
If applicable, add screenshots or logs.

**Environment**
- OS: [e.g., Ubuntu 22.04]
- Go Version: [e.g., 1.24.0]
- Evolution GO Version: [e.g., v1.0.0]
- PostgreSQL Version: [e.g., 15.2]

**Additional Information**
Any other context about the problem.
```

---

## Suggesting Features

### Feature Request Template

```markdown
**Feature Description**
A clear description of the proposed feature.

**Problem It Solves**
What problem would this feature solve?

**Proposed Solution**
How do you imagine this feature working?

**Alternatives Considered**
What other approaches have you considered?

**Additional Information**
Mockups, examples, references, etc.
```

---

## Pull Requests

### Process

1. **Fork** the repository
2. **Clone** your fork: `git clone https://git.evochat.com/SEU-USUARIO/evolution-go.git`
3. **Create a branch**: `git checkout -b feature/minha-feature`
4. **Develop** and **commit** your changes
5. **Push**: `git push origin feature/minha-feature`
6. **Open a PR** in the original repository

### PR Checklist

- [ ] Code follows the project standards
- [ ] Code has been formatted (`make fmt`)
- [ ] Lint passes without errors (`make lint`)
- [ ] Documentation has been updated, if needed
- [ ] Swagger has been updated (`make swagger`) if endpoints changed
- [ ] Commit messages are descriptive

### Commit Convention

Use [Conventional Commits](https://www.conventionalcommits.org/):

```bash
# Feature
git commit -m "feat: add support for sending audio"

# Bug fix
git commit -m "fix: correct error when deleting an instance"

# Documentation
git commit -m "docs: update the installation guide"

# Refactoring
git commit -m "refactor: simplify connection logic"

# Chore (maintenance)
git commit -m "chore: update dependencies"

# Performance
git commit -m "perf: optimize message listing query"
```

### Detailed Commit Messages

```bash
git commit -m "feat: add message search endpoint

- Implement GET /message/search
- Add filters for date, sender, and text
- Include pagination (limit/offset)
- Update Swagger documentation

Closes #42"
```

---

## Code Standards

### Go Formatting

```bash
# Always format before committing
make fmt

# Or run manually
go fmt ./...
goimports -w .
```

### Linting

```bash
# Run lint
make lint

# Fix automatically when possible
golangci-lint run --fix
```

### Code Structure

Follow the **Handler → Service → Repository** pattern:

```go
// pkg/mymodule/handler.go
package mymodule

type MyHandler struct {
    service MyService
}

func (h *MyHandler) Create(c *gin.Context) {
    // Validate input
    // Call the service
    // Return the response
}

// pkg/mymodule/service.go
type MyService interface {
    Create(dto CreateDTO) (*Model, error)
}

type myService struct {
    repo MyRepository
}

func (s *myService) Create(dto CreateDTO) (*Model, error) {
    // Business logic
    // Call the repository
    return model, nil
}

// pkg/mymodule/repository.go
type MyRepository interface {
    Save(model *Model) error
}

type myRepository struct {
    db *gorm.DB
}

func (r *myRepository) Save(model *Model) error {
    return r.db.Create(model).Error
}
```

### Swagger Documentation

Always document public endpoints:

```go
// GetInstance returns an instance by ID.
//
// @Summary Get instance
// @Description Returns details for a WhatsApp instance
// @Tags instance
// @Accept json
// @Produce json
// @Param instanceName path string true "Instance name"
// @Success 200 {object} Instance
// @Failure 404 {object} ErrorResponse
// @Security ApiKeyAuth
// @Router /instance/{instanceName} [get]
func (h *InstanceHandler) GetInstance(c *gin.Context) {
    // ...
}
```

---

## Review Process

### What Reviewers Evaluate

- **Functionality**: Does the code do what it should?
- **Quality**: Is the code clean, readable, and maintainable?
- **Performance**: Are there performance problems?
- **Security**: Are there vulnerabilities?
- **Tests**: Is coverage adequate, when tests exist?
- **Documentation**: Is it up to date?

### Expected Timeline

- **First review**: 1-3 business days
- **Follow-up reviews**: 1-2 business days
- **Merge**: After approval from at least one maintainer

### Responding to Feedback

- Be receptive to suggestions
- Ask questions if something is unclear
- Update the code based on feedback
- Force-pushing (`git push -f`) is OK during review

### After the Merge

- Delete your branch: `git branch -d feature/minha-feature`
- Update your fork: `git pull upstream main`

---

## Useful Resources

- **Issues**: https://git.evoai.app/Evolution/evolution-go/issues
- **Pull Requests**: https://git.evoai.app/Evolution/evolution-go/merge_requests
- **Documentation**: https://git.evoai.app/Evolution/evolution-go/-/wikis
- **Go Style Guide**: https://google.github.io/styleguide/go/
- **Effective Go**: https://go.dev/doc/effective_go

---

**Thank you for contributing!**

**Maintained by**: EvoAI Services Team
