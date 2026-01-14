# flolyt-go

flolyt API

---

## DB Schema Migration Files
Find migration files in /migrations.
Migration is done using [Migrate](https://pkg.go.dev/github.com/golang-migrate/migrate/v4#section-readme).
See [Guideline](https://github.com/golang-migrate/migrate/blob/v4.18.1/MIGRATIONS.md) on migration file name format.

---

## Getting Started

Follow these steps to compile and run the application:

### Prerequisites
- [Go](https://golang.org/dl/) (version 1.23 or higher)
- A configured `.env` file at the project root with all required environment variables
- Migration files located in the `migrations` folder at the project root

### Steps to Run

1. **Clone the repository**:
   ```bash
   git clone https://github.com/saviganga/flolyt
   cd flolyt
   ```

2. **Prepare the environment**:
    - Ensure your `.env` file is in the same directory as the compiled binary.
    - Ensure the `migrations` folder is also in the same directory as the compiled binary.

3. **Build the binary**:
   ```bash
   go build -o flolyt
   ```

4. **Optional: make the binary executable**
    ```bash
   chmod +x flolyt
   ```

5. **Run the application**:
   ```bash
   ./flolyt
   ```

### Notes
- Migrations are run as a standalone script
- To run migrations for the different schemas, input correct values for -schema and -dir, then run the commands below
   1. public schema: 
   ```bash
   go run cmd/migrate.go -schema=public -dir=./migrations   
   ```
---
