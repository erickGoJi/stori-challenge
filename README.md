Collecting workspace information# Stori Challenge - CSV Transaction Processor

A serverless application that processes CSV transaction files uploaded to AWS S3 and sends email summaries using AWS Lambda and Go.

## What This Project Does

This application automatically processes financial transaction CSV files and generates account summary reports. When a CSV file is uploaded to a designated S3 bucket, an AWS Lambda function:

1. Reads and parses the transaction data
2. Calculates account balance and monthly statistics (average credits/debits)
3. Sends a formatted HTML email report to specified recipients

The project demonstrates cloud-native architecture using AWS services and follows clean architecture principles with Go.

## Why This Project Is Useful

- **Automated Processing**: No manual intervention needed - transactions are processed automatically on upload
- **Serverless Architecture**: Cost-effective, scales automatically, and requires no server management
- **Clean Architecture**: Well-structured codebase with clear separation of concerns (domain, infrastructure, service layers)
- **Comprehensive Testing**: Includes unit tests for core functionality
- **Production-Ready**: Uses structured logging (zap), proper error handling, and AWS best practices

## Key Features

- CSV transaction parsing with flexible date format support
- Monthly transaction aggregation and statistics
- HTML email reports with embedded SVG logos
- Docker support for local development
- Serverless Framework deployment configuration
- Comprehensive test coverage

## Getting Started

### Prerequisites

- Go 1.24.4 or later
- AWS CLI configured with appropriate credentials
- Serverless Framework (`npm install -g serverless`)
- Docker (optional, for containerized execution)
- Make (optional, for using Makefile commands)

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd stori-challenge
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure environment variables**
   
   Create a .env file or set environment variables:
   ```bash
   export SMTP_USER=your_smtp_user
   export SMTP_PASS=your_smtp_password
   export S3_BUCKET=your-s3-bucket-name
   ```

   Or create a smtp_config.json file:
   ```json
   {
     "smtp_host": "sandbox.smtp.mailtrap.io",
     "smtp_port": "587",
     "smtp_user": "your_user",
     "smtp_pass": "your_pass",
     "smtp_from": "sender@example.com"
   }
   ```

### Usage

#### Local Execution

Run the application locally with a CSV file:

```bash
go run cmd/app/main.go
```

This will process the transactions.csv file in the root directory.

#### Docker Execution

Build and run using Docker:

```bash
docker compose up
```

#### AWS Lambda Deployment

1. **Build the Lambda binary**
   ```bash
   make build
   ```

2. **Package for deployment**
   ```bash
   make zip
   ```

3. **Deploy to AWS**
   ```bash
   make deploy
   ```

   Or specify a stage:
   ```bash
   make deploy STAGE=prod
   ```

4. **View logs**
   ```bash
   make logs
   ```

### CSV File Format

The application expects CSV files with the following structure:

```csv
id,date,amount
0,2021-07-15,+60.5
1,2021-07-18,-20.46
2,2021-07-20,+100.0
```

**Supported Date Formats:**
- `07/15` (MM/DD)
- `07/15/2021` (MM/DD/YYYY)
- `2021-07-15` (YYYY-MM-DD)
- `7/15/2021` (M/D/YYYY - without leading zeros)

### Project Structure

```
.
├── cmd/
│   ├── app/           # Standalone application entry point
│   └── lambda/        # AWS Lambda handler
├── internal/
│   ├── domain/        # Domain models and business logic
│   ├── infra/         # Infrastructure layer (CSV reader, email sender)
│   └── service/       # Application services
├── pkg/
│   └── utils/         # Utility functions (date parsing)
├── test/
│   └── mock/          # Test mocks
├── serverless.yml     # Serverless Framework configuration
├── makefile           # Build and deployment commands
└── dockerfile         # Docker configuration
```

## Running Tests

Execute the test suite:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

## Where to Get Help

- **Issues**: Open an issue in the GitHub repository for bugs or feature requests
- **Documentation**: Review the code documentation in internal directories
- **Examples**: See example.html for email template output

## Architecture Overview

The application follows **Clean Architecture** principles:

- **Domain Layer** (`internal/domain/`): Core business entities and logic
  - `Transaction`: Transaction model with credit/debit logic
  - `AccountSummary`: Summary aggregation models

- **Infrastructure Layer** (`internal/infra/`): External integrations
  - `csvreader`: CSV parsing with flexible date support
  - `email`: SMTP email sending with HTML templates

- **Service Layer** (`internal/service/`): Application logic
  - `processor`: Transaction aggregation and statistics

## Deployment Configuration

The serverless.yml defines:
- Lambda function with ARM64 architecture
- S3 event trigger for automatic processing
- IAM permissions for S3 and SES
- Environment variable configuration

## Who Maintains This Project

This project was created as part of the Stori technical challenge.

For contributions, please ensure:
- All tests pass (`go test ./...`)
- Code follows Go conventions and project structure
- Commit messages are clear and descriptive

---

**Technologies Used:** Go, AWS Lambda, AWS S3, AWS SES, Serverless Framework, Docker, Zap Logger