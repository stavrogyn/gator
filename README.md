# gogregator

An RSS aggregator CLI tool built with Go and PostgreSQL.

## Prerequisites

Before running gogregator, ensure you have:

- **PostgreSQL** (version 15 or higher) installed and running
- **Go** (version 1.25 or higher) installed

### Installing PostgreSQL

- **macOS**: `brew install postgresql@15`
- **Linux**: `sudo apt-get install postgresql` (Ubuntu/Debian) or `sudo yum install postgresql` (RHEL/CentOS)
- **Windows**: Download from [postgresql.org](https://www.postgresql.org/download/windows/)

### Installing Go

- Download from [go.dev](https://go.dev/dl/)
- Or use `brew install go` on macOS
- Or use version manager like `asdf`

## Installation

Install the gogregator CLI tool:

```bash
go install
```

This will install the `gogregator` command to your `$GOPATH/bin` (or `$HOME/go/bin`).

Make sure `$HOME/go/bin` is in your `PATH`:

```bash
echo 'export PATH=$PATH:$HOME/go/bin' >> ~/.zshrc  # For zsh
# or
echo 'export PATH=$PATH:$HOME/go/bin' >> ~/.bashrc  # For bash
```

## Setup

### 1. Create Database

Create a PostgreSQL database:

```bash
createdb gator
# Or use psql: CREATE DATABASE gator;
```

### 2. Configure Database Connection

Create a configuration file in your home directory:

```bash
# Create config file
cat > ~/.gatorconfig.json << EOF
{
  "db_url": "postgres://<username>:@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
EOF
```

**Important**: Replace the username (`username`) and database name (`gator`) with your PostgreSQL username and preferred database name.

### 3. Run Migrations

From the project directory, run:

```bash
make migration-up
```

This will set up the database schema with tables for users, feeds, posts, and feed follows.

## Usage

After setup, you can use gogregator with the following commands:

### User Management

- **`gogregator register <username>`** - Create a new user account
- **`gogregator login <username>`** - Log in as a specific user
- **`gogregator users`** - List all users (current user marked with \*)
- **`gogregator reset`** - Reset the current user session

### Feed Management

- **`gogregator addfeed <url>`** - Add a new RSS feed to follow (requires login)
- **`gogregator feeds`** - List all feeds
- **`gogregator follow <url>`** - Follow an existing feed (requires login)
- **`gogregator following`** - Show feeds you're following (requires login)
- **`gogregator unfollow <url>`** - Unfollow a feed (requires login)

### Aggregation

- **`gogregator agg <interval>`** - Start aggregating posts from a feeds table at specified interval (requires login)
  - Example: `gogregator agg 30s` (every 30 seconds)
  - Example: `gogregator agg 5m` (every 5 minutes)

### Browsing Posts

- **`gogregator browse`** - Browse posts from feeds you follow (requires login)

## Examples

```bash
# Register and login
gogregator register alice
gogregator login alice

# Add and follow a feed
gogregator addfeed https://www.example.com/rss

# Start aggregating posts
gogregator agg https://www.example.com/rss 1m

# Browse your feeds
gogregator browse

# List your followed feeds
gogregator following
```

## Development

### Regenerating Database Code

When you modify SQL queries, regenerate the code:

```bash
make generate
```

### Running Migrations

- **Up**: `make migration-up`
- **Down**: `make migration-down`

## Project Structure

```
gogregator/
├── main.go                 # Main entry point
├── internal/
│   ├── config/            # Configuration management
│   └── database/          # Generated SQL code
├── pkg/
│   └── rss/               # RSS feed parsing
├── sql/
│   ├── schema/            # Database migrations
│   └── queries/           # SQL queries
└── Makefile               # Build and migration commands
```

## License

MIT
