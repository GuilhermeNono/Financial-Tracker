# 💸 Financial Tracker (CLI)

A simple command-line expense tracker built with Go, inspired by the [Expense Tracker project from roadmap.sh](https://roadmap.sh/projects/expense-tracker).

> Track your money flow from the terminal: add movements, list history, and evolve the project step by step.

## ✨ Project Goal

This project follows the roadmap.sh challenge style and is being built incrementally.

- ✅ Start with core CLI commands
- ✅ Persist data in a database
- 🛠️ Expand with delete and summary features
- 🚀 Keep improving with better DX, configs, and reports

## 🧩 Current Features

- ✅ `add`: create a financial movement (`description` + `amount`)
- ✅ `list`: list all saved movements
- ⏳ `delete`: command scaffold exists, logic not implemented yet
- ⏳ `summary`: command scaffold exists, logic not implemented yet

## 🛠️ Tech Stack

- **Language:** Go
- **CLI framework:** Cobra
- **Database:** Microsoft SQL Server (`go-mssqldb`)

## 📁 Project Structure

```text
FinancialTracker/
├── cmd/                  # CLI commands (add, list, delete, summary)
├── database/
│   ├── databaseContext.go
│   └── financial/        # data access for movements
├── model/                # domain models
├── main.go               # application entry point
└── go.mod
```

## ✅ Prerequisites

- Go installed (the project currently declares Go `1.26` in `go.mod`)
- A running SQL Server instance
- A database named `financial`

> Current connection is hardcoded in `database/databaseContext.go`. Consider moving it to environment variables before production usage.

## 🗄️ Database Setup (minimal)

Use a table compatible with the current code:

```sql
CREATE TABLE movements (
  id UNIQUEIDENTIFIER NOT NULL DEFAULT NEWID() PRIMARY KEY,
  description NVARCHAR(255) NOT NULL,
  amount FLOAT NOT NULL,
  createdAt DATETIME NOT NULL DEFAULT GETDATE()
);
```

## ▶️ Run the Project

```bash
go run . --help
```

Build a binary:

```bash
go build -o dist/financial-tracker .
./dist/financial-tracker --help
```

## 💡 Usage Examples

Add a movement:

```bash
go run . add --description "Salary" --amount 5000
```

Add an expense:

```bash
go run . add --description "Rent" --amount -1800
```

List movements:

```bash
go run . list
```

## 🧭 Roadmap Style Progress

- [x] Add movement from CLI
- [x] Persist movement in database
- [x] List movements
- [ ] Delete movement
- [ ] Show summary report
- [ ] Move database config to environment variables
- [ ] Improve output formatting (table/currency)
- [ ] Add tests

## ⚠️ Notes

- This is a learning project and still under active development.
- Some command descriptions/messages are currently in Portuguese in code and may be standardized to English later.

---

If you want, the next step can be implementing `delete` with an `--id` flag and then adding a proper `summary` command with totals for income vs expenses.

