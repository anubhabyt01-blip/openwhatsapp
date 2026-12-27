# Media Storage

Evolution GO's media file storage system. Supports MinIO, Amazon S3, and other S3-compatible services.

## 📋 Contents

- [Overview](#overview)
- [Configuration](#configuration)
- [File Structure](#file-structure)
- [Presigned URLs](#presigned-urls)
- [Compatible Providers](#compatible-providers)
- [Practical Examples](#practical-examples)
- [Best Practices](#best-practices)

---

## Overview

Evolution GO stores media files (images, videos, audio, documents) in **S3-compatible object storage**. This includes services such as MinIO, Amazon S3, Backblaze B2, DigitalOcean Spaces, and others.

### Why Object Storage?

**Advantages**:
- ✅ Scalable: supports terabytes or petabytes of data
- ✅ Distributed: high availability and redundancy
- ✅ Cost-effective: competitive pricing compared with traditional storage
- ✅ CDN integration: fast access worldwide
- ✅ Lifecycle policies: automatic cleanup of old files

**Compared with local disk storage**:
- ❌ Local storage does not scale horizontally
- ❌ Risk of data loss if the server fails
- ❌ Makes cluster deployments more complicated
- ❌ No geographic redundancy

### Architecture

```
┌─────────────┐
│  WhatsApp   │ Sends media
└──────┬──────┘
       │
       ▼
┌──────────────┐
│ Evolution GO │ Receives file
└──────┬───────┘
       │
       ▼
┌──────────────────────────────────────┐
│      MediaStorage Interface           │
└───────────────┬──────────────────────┘
                │
                ▼
┌─────────────────────────────────────┐
│       MinIO Storage Impl             │
│  (S3-Compatible Object Storage)      │
└───────────────┬─────────────────────┘
                │
                ▼
    ┌───────────────────────┐
    │   MinIO Server        │
    │   (or S3, B2, etc.)   │
    └───────────────────────┘
                │
                ▼
        ┌──────────────┐
        │  Bucket      │
        │  evolution-  │
        │  go-medias/  │
        └──────────────┘
```

---

## Configuration

### Environment Variables

```env
# MinIO/S3 endpoint
MINIO_ENDPOINT=s3.amazonaws.com

# Credentials
MINIO_ACCESS_KEY=your-access-key
MINIO_SECRET_KEY=your-secret-key

# Bucket
MINIO_BUCKET=evolution-go-media

# Region (for AWS S3)
MINIO_REGION=us-east-1

# Use SSL (true/false)
MINIO_USE_SSL=true
```

### Example: Local MinIO (Docker)

```bash
# Run the MinIO server
docker run -d   --name minio   -p 9000:9000   -p 9001:9001   -e MINIO_ROOT_USER=admin   -e MINIO_ROOT_PASSWORD=password   -v minio_data:/data   minio/minio server /data --console-address ":9001"

# Create a bucket with mc (MinIO Client)
docker run --rm   --network host   minio/mc alias set local http://localhost:9000 admin password

docker run --rm   --network host   minio/mc mb local/evolution-go-media

# .env
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=admin
MINIO_SECRET_KEY=password
MINIO_BUCKET=evolution-go-media
MINIO_REGION=us-east-1
MINIO_USE_SSL=false
```

**Web console**: http://localhost:9001

### Example: AWS S3

```env
MINIO_ENDPOINT=s3.amazonaws.com
MINIO_ACCESS_KEY=AKIAIOSFODNN7EXAMPLE
MINIO_SECRET_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
MINIO_BUCKET=my-evolution-bucket
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```

### Example: Backblaze B2

```env
MINIO_ENDPOINT=s3.us-west-004.backblazeb2.com
MINIO_ACCESS_KEY=your-key-id
MINIO_SECRET_KEY=your-application-key
MINIO_BUCKET=my-bucket
MINIO_REGION=us-west-004
MINIO_USE_SSL=true
```

### Example: DigitalOcean Spaces

```env
MINIO_ENDPOINT=nyc3.digitaloceanspaces.com
MINIO_ACCESS_KEY=your-spaces-key
MINIO_SECRET_KEY=your-spaces-secret
MINIO_BUCKET=my-space
MINIO_REGION=nyc3
MINIO_USE_SSL=true
```

---

## File Structure

### Organization

Files are stored in an organized structure:

```
bucket-name/
└── evolution-go-medias/
    ├── image-abc123.jpg
    ├── video-def456.mp4
    ├── audio-ghi789.ogg
    └── document-jkl012.pdf
```

### File Paths

All files are automatically stored in the `evolution-go-medias/` directory:

**Examples**:
- File: `photo-123.jpg` → Path: `evolution-go-medias/photo-123.jpg`
- File: `video-456.mp4` → Path: `evolution-go-medias/video-456.mp4`
- File: `document-789.pdf` → Path: `evolution-go-medias/document-789.pdf`

---

## Presigned URLs

### What Are They?

**Presigned URLs** are temporary URLs that provide access to private files without exposing your access credentials.

**Features**:
- ✅ Valid for a limited time (default: 7 days)
- ✅ Do not require additional authentication
- ✅ Cryptographically signed for security
- ✅ Can be shared publicly while valid

### How They Work

When you store or request access to a file, Evolution GO automatically generates a presigned URL that is valid for 7 days.

**Example presigned URL**:
```
https://s3.amazonaws.com/evolution-go-media/evolution-go-medias/photo-123.jpg?
X-Amz-Algorithm=AWS4-HMAC-SHA256&
X-Amz-Credential=AKIAIOSFODNN7EXAMPLE%2F20250111%2Fus-east-1%2Fs3%2Faws4_request&
X-Amz-Date=20250111T100000Z&
X-Amz-Expires=604800&
X-Amz-SignedHeaders=host&
X-Amz-Signature=abc123def456...
```

### Expiration

**Expiration time**: 7 days (168 hours)

**After expiration**:
- The URL returns `403 Forbidden`
- Generate a new URL through the API

---

## Compatible Providers

### Amazon S3

**Configuration**:
```env
MINIO_ENDPOINT=s3.amazonaws.com
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```

**Advantages**:
- ✅ Most reliable and well-tested
- ✅ CloudFront (CDN) integration
- ✅ Advanced lifecycle policies
- ✅ Object versioning

**Disadvantages**:
- ❌ More expensive than alternatives
- ❌ Vendor lock-in

### MinIO (Self-hosted)

**Configuration**:
```env
MINIO_ENDPOINT=minio.my-domain.com:9000
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```

**Advantages**:
- ✅ Free (self-hosted)
- ✅ Full control
- ✅ S3 API compatible
- ✅ Good for development

**Disadvantages**:
- ❌ You manage the infrastructure
- ❌ Requires HA configuration

### Backblaze B2

**Configuration**:
```env
MINIO_ENDPOINT=s3.us-west-004.backblazeb2.com
MINIO_REGION=us-west-004
MINIO_USE_SSL=true
```

**Advantages**:
- ✅ Much cheaper than S3 (one quarter of the price)
- ✅ Free egress (up to 3x storage)
- ✅ S3-compatible

**Disadvantages**:
- ❌ Does not support bucket policies (uses presigned URLs)
- ❌ Fewer integrations than AWS

### DigitalOcean Spaces

**Configuration**:
```env
MINIO_ENDPOINT=nyc3.digitaloceanspaces.com
MINIO_REGION=nyc3
MINIO_USE_SSL=true
```

**Advantages**:
- ✅ Fixed price ($5/month for 250GB)
- ✅ CDN included
- ✅ Easy to configure

**Disadvantages**:
- ❌ 250GB limit on the basic plan
- ❌ Fewer features than S3

### Wasabi

**Configuration**:
```env
MINIO_ENDPOINT=s3.wasabisys.com
MINIO_REGION=us-east-1
MINIO_USE_SSL=true
```

**Advantages**:
- ✅ No egress charges
- ✅ Competitive pricing
- ✅ S3-compatible

---

## Practical Examples

### 1. Upload Media

When WhatsApp receives an image, video, or document:
1. Evolution GO downloads the file
2. Stores it automatically in the configured object storage
3. Generates a presigned access URL
4. Includes the URL in the API response or event

### 2. Access Stored Media

To access a file that is already stored:
- Use the presigned URL returned during upload
- If the URL has expired (>7 days), request a new one through the API

### 3. Clean Up Old Files

Configure lifecycle policies with your provider to automatically delete old files:
- **AWS S3**: Configure lifecycle rules in the console
- **MinIO**: Use the `mc ilm` command to configure policies
- **Others**: See your provider's documentation

---

## Best Practices

### 1. Use Unique File Names

Generate unique names for each file to avoid overwriting existing files:

**❌ Avoid**: Generic names such as `photo.jpg`, `video.mp4`

**✅ Recommended**: Use unique identifiers such as UUIDs or timestamps:
- `photo-abc123-def456-ghi789.jpg`
- `video-20250111-103045.mp4`
- `document-550e8400-e29b-41d4.pdf`

### 2. Set the Correct Content-Type

Evolution GO automatically sets Content-Type based on the file extension:
- `.jpg`, `.jpeg` → `image/jpeg`
- `.png` → `image/png`
- `.mp4` → `video/mp4`
- `.pdf` → `application/pdf`
- `.ogg` → `audio/ogg`

### 3. Configure Lifecycle Policies

**AWS S3**:
```json
{
  "Rules": [
    {
      "Id": "delete-old-media",
      "Status": "Enabled",
      "Prefix": "evolution-go-medias/",
      "Expiration": {
        "Days": 30
      }
    }
  ]
}
```

**MinIO**:
```bash
mc ilm add local/evolution-go-media   --prefix "evolution-go-medias/"   --expiry-days 30
```

### 4. Use a CDN for Distribution

**CloudFront (AWS)**:
1. Create a CloudFront distribution
2. Set the S3 bucket as the origin
3. URLs look like: `https://d123456.cloudfront.net/evolution-go-medias/photo.jpg`

**DigitalOcean Spaces CDN** (automatic):
```
https://bucket-name.nyc3.cdn.digitaloceanspaces.com/file.jpg
```

### 5. Monitor Usage and Costs

```bash
# AWS S3 - Total bucket size
aws s3 ls s3://bucket-name --recursive --summarize | grep "Total Size"

# MinIO
mc du local/evolution-go-media
```

### 6. Compress Images When Possible

To reduce storage and transfer costs:
- Compress images before storing them
- Use modern formats such as WebP when possible
- Set JPEG quality to 80-90% (reduces size without significant quality loss)

### 7. Track Usage and Costs Regularly

Keep track of:
- Total bucket size
- Number of stored files
- Monthly storage and transfer costs
- Expired presigned URLs

---

## Troubleshooting

### Error: “failed to create MinIO client”

**Cause**: Incorrect credentials or endpoint.

**Solution**:
```bash
# Test the connection with mc
mc alias set test https://endpoint access-key secret-key
mc ls test
```

### Error: “bucket does not exist”

**Cause**: The bucket has not been created.

**Solution**:
```bash
# Create a bucket
mc mb test/evolution-go-media

# Or with AWS CLI
aws s3 mb s3://evolution-go-media
```

### URLs Return 403 Forbidden

**Cause 1**: The presigned URL expired (>7 days).

**Solution**: Generate a new URL with `GetURL()`.

**Cause 2**: Incorrect bucket policy.

**Solution**: Use presigned URLs (they work regardless of bucket policy).

### Upload Is Too Slow

**Cause**: Network latency to a distant region.

**Solution**:
1. Use a region closer to the server
2. Use multipart upload for large files (>5MB)
3. Set an appropriate timeout

---

## Next Steps

- [Event System](./events-system.md) - Receive upload notifications
- [QR Code Connection](./qrcode-connection.md) - WhatsApp authentication
- [Multi-Device](./multi-device.md) - Multi-Device support
- [Messages API](../guias-api/api-messages.md) - Send media through the API

---

**Documentation generated for Evolution GO v1.0**
