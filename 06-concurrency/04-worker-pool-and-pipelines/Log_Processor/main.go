package main

import "fmt"

type Level string

const (
	LEVELINFO  Level = "INFO"
	LEVELWARN  Level = "WARN"
	LEVELERROR Level = "ERROR"
)

type LogEntry struct {
	ID      int
	Level   Level
	Message string
}

func generate(entries []LogEntry) <-chan LogEntry {
	out := make(chan LogEntry, len(entries))
	for _, log := range entries {
		out <- log
	}
	close(out)
	return out
}

func filterErrors(in <-chan LogEntry) <-chan LogEntry {
	out := make(chan LogEntry)
	go func() {
		for log := range in {
			if log.Level == LEVELERROR {
				out <- log
			}
		}
		close(out)
	}()
	return out
}

func format(in <-chan LogEntry) <-chan string {
	out := make(chan string)
	go func() {
		for log := range in {
			out <- fmt.Sprintf("[%s] #%d: %s", log.Level, log.ID, log.Message)
		}
		close(out)
	}()
	return out
}

func main() {
	entries := []LogEntry{
		{1, LEVELINFO, "server started"},
		{2, LEVELERROR, "database connection failed"},
		{3, LEVELWARN, "high memory usage"},
		{4, LEVELERROR, "null pointer dereference"},
		{5, LEVELINFO, "request processed"},
		{6, LEVELERROR, "timeout exceeded"},
	}

	logEntries := generate(entries)
	errorEntries := filterErrors(logEntries)
	formattedLogs := format(errorEntries)

	for msg := range formattedLogs {
		fmt.Println(msg)
	}
}
