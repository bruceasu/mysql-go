package main

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	var (
		command    string
		sqlFile    string
		tuplesOnly bool
		host       string
		port       string
		dbname     string
		username   string
		exportMode bool
		outputFile string
	)

	i := 0
	for i < len(args) {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-?":
			printHelp()
			return 0
		case (arg == "-e" || arg == "-c") && i+1 < len(args):
			command = args[i+1]
			i += 2
		case strings.HasPrefix(arg, "-e") && len(arg) > 2:
			command = arg[2:]
			i++
		case arg == "-f" && i+1 < len(args):
			sqlFile = args[i+1]
			i += 2
		case arg == "-t", arg == "-N":
			tuplesOnly = true
			i++
		case arg == "-export":
			exportMode = true
			i++
		case arg == "--output" && i+1 < len(args):
			outputFile = args[i+1]
			i += 2
		case arg == "-q", arg == "-B", arg == "--batch":
			i++
		case (arg == "-h" || arg == "--host") && i+1 < len(args):
			host = args[i+1]
			i += 2
		case (arg == "-P" || arg == "--port") && i+1 < len(args):
			port = args[i+1]
			i += 2
		case (arg == "-D" || arg == "--database") && i+1 < len(args):
			dbname = args[i+1]
			i += 2
		case (arg == "-u" || arg == "--user") && i+1 < len(args):
			username = args[i+1]
			i += 2
		case arg == "-p" && i+1 < len(args):
			os.Setenv("MYSQL_PWD", args[i+1])
			i += 2
		case strings.HasPrefix(arg, "-p") && len(arg) > 2:
			os.Setenv("MYSQL_PWD", arg[2:])
			i++
		default:
			if !strings.HasPrefix(arg, "-") && dbname == "" {
				dbname = arg
				i++
			} else {
				fmt.Fprintf(os.Stderr, "mysql-go: unknown option: %s\n", arg)
				return 1
			}
		}
	}

	for i := 0; i < len(args); i++ {
		if args[i] == "-import" && i+1 < len(args) {
			return runImport(args[i+1])
		}
	}

	if command != "" && sqlFile != "" {
		fmt.Fprintln(os.Stderr, "mysql-go: -e/-c and -f are mutually exclusive")
		return 1
	}
	if sqlFile != "" {
		var data []byte
		var err error
		if sqlFile == "-" {
			data, err = io.ReadAll(os.Stdin)
		} else {
			data, err = os.ReadFile(sqlFile)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "mysql-go: reading %s: %v\n", sqlFile, err)
			return 1
		}
		command = strings.TrimSpace(string(data))
	}
	if command == "" {
		fmt.Fprintln(os.Stderr, "mysql-go: -e <command> or -f <file> is required")
		return 1
	}

	if host == "" {
		host = envOrDefault("MYSQL_HOST", "localhost")
	}
	if port == "" {
		port = envOrDefault("MYSQL_TCP_PORT", "3306")
	}
	if dbname == "" {
		dbname = os.Getenv("MYSQL_DATABASE")
	}
	if username == "" {
		username = os.Getenv("MYSQL_USER")
		if username == "" {
			username = os.Getenv("USER")
		}
	}
	if dbname == "" {
		fmt.Fprintln(os.Stderr, "mysql-go: database name required (MYSQL_DATABASE or -D)")
		return 1
	}
	if username == "" {
		fmt.Fprintln(os.Stderr, "mysql-go: username required (MYSQL_USER or -u)")
		return 1
	}

	password := os.Getenv("MYSQL_PWD")
	if password == "" {
		password = lookupMyCnfPassword(host, port, username)
	}

	tls := envOrDefault("MYSQL_SSL_MODE", "false")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?tls=%s&charset=utf8mb4&parseTime=true",
		username, password, host, port, dbname, tls)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mysql-go: connection error: %v\n", err)
		return 1
	}
	defer db.Close()

	trimmed := strings.TrimSpace(command)
	upper := strings.ToUpper(trimmed)
	if strings.HasPrefix(upper, "SELECT") ||
		strings.HasPrefix(upper, "SHOW") ||
		strings.HasPrefix(upper, "DESCRIBE") ||
		strings.HasPrefix(upper, "DESC ") ||
		strings.HasPrefix(upper, "EXPLAIN") ||
		strings.HasPrefix(upper, "WITH") {
		rows, err := db.Query(command)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mysql-go: query error: %v\n", err)
			return 1
		}
		defer rows.Close()

		cols, err := rows.Columns()
		if err != nil {
			fmt.Fprintf(os.Stderr, "mysql-go: columns error: %v\n", err)
			return 1
		}
		values := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for j := range values {
			ptrs[j] = &values[j]
		}
		if exportMode {
			if err := runExportCSV(rows, cols, values, ptrs, outputFile, tuplesOnly); err != nil {
				fmt.Fprintf(os.Stderr, "mysql-go: %v\n", err)
				return 1
			}
		} else {
			if err := runTextOutput(rows, cols, values, ptrs, outputFile, tuplesOnly); err != nil {
				fmt.Fprintf(os.Stderr, "mysql-go: %v\n", err)
				return 1
			}
		}
		if err := rows.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "mysql-go: rows error: %v\n", err)
			return 1
		}
		return 0
	}

	result, err := db.Exec(command)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mysql-go: exec error: %v\n", err)
		return 1
	}
	affected, _ := result.RowsAffected()
	if affected > 0 {
		fmt.Fprintf(os.Stderr, "Rows affected: %d\n", affected)
	}
	return 0
}

func printHelp() {
	help := `mysql-go: lightweight mysql CLI replacement for ECS Fargate containers.

Usage:
  mysql-go [OPTIONS] [database]

Options:
  -e "SQL"              Execute a SQL command string
  -c "SQL"              Execute a SQL command string (psql-go compatible alias)
  -f <file>             Read SQL from file ("-" for stdin; mutually exclusive with -e/-c)
  -t                    Tuples-only output (no column headers)
  -N                    Skip column names (alias for -t)
  -export               Export query results as CSV format
  --output <file>       Output results to specified file instead of terminal
  -import <control.toml> Run import by control file
  -B, --batch           Batch mode (accepted, always enabled)
  -q                    Quiet mode (accepted, no-op)
  -h, --host HOST       Database server host (default: MYSQL_HOST or localhost)
  -P, --port PORT       Database server port (default: MYSQL_TCP_PORT or 3306)
  -D, --database DB     Database name (default: MYSQL_DATABASE)
  -u, --user USER       Database user (default: MYSQL_USER or USER)
  -p[PASSWORD]          Database password (prefer MYSQL_PWD env var)
  --help, -?            Show this help message
`
	fmt.Print(help)
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
