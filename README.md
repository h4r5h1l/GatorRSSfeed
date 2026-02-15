
# GatorRSSfeed

## Prerequisites

You'll need the following installed on your system:
- **PostgreSQL** - for data persistence
- **Go** - for running and building the application

## Installation

Install the gator CLI using Go:

```bash
go install github.com/h4r5h1l/GatorRSSfeed@latest
```

## Setup and Usage

### Configuration

Create a `.gatorconfig.json` file in your home directory:

```json
{
    "db_url": "postgres://user:password@localhost/gator"
}
```

Update the database URL with your PostgreSQL credentials.

### Running the Program

```bash
gator
```

### Available Commands

- `gator add-feed <name> <url>` - Subscribe to a new RSS feed
- `gator feeds` - List all subscribed feeds
- `gator browse` - View feed posts
- `gator login <username>` - Authenticate user
- `gator register <username>` - Create a new account
