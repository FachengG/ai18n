package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/FachengG/ai18n"
)

// handleAgentRead implements `ain agent-read` (alias `agent_read`), printing
// embedded offline standards/reference docs for coding agents without needing
// project config or network access.
func handleAgentRead(g globals, args []string, stdout, stderr io.Writer) int {
	var list, jsonOut bool
	c := newCommand("agent-read", g, func(fs *flag.FlagSet) {
		fs.BoolVar(&list, "list", false, "list available agent doc topics and exit")
		fs.BoolVar(&jsonOut, "json", false, "print JSON topic metadata/document content")
	})
	pos, code, done := c.parse(args, stdout, stderr)
	if done {
		return code
	}
	if len(pos) > 1 {
		return usageError("agent-read", "agent-read accepts at most one topic (run `ain agent-read --list`)", stderr)
	}
	if list {
		if len(pos) > 0 {
			return usageError("agent-read", "--list does not take a topic", stderr)
		}
		index := ai18n.AgentTopicIndexInfo()
		if jsonOut {
			if err := writeJSON(stdout, index); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
				return 1
			}
			return 0
		}
		for _, topic := range index.Topics {
			_, _ = fmt.Fprintf(stdout, "%-22s %s\n", topic.Name, topic.Title)
		}
		return 0
	}
	topic := ""
	if len(pos) == 1 {
		topic = strings.TrimSpace(pos[0])
		if topic == "" {
			return usageError("agent-read", "agent-read topic must not be empty (run `ain agent-read --list`)", stderr)
		}
	}
	if topic == "" {
		if jsonOut {
			if err := writeJSON(stdout, ai18n.AgentTopicIndexInfo()); err != nil {
				_, _ = fmt.Fprintln(stderr, "ai18n:", err)
				return 1
			}
			return 0
		}
		_, _ = fmt.Fprint(stdout, ai18n.AgentIndexMarkdown())
		return 0
	}
	doc, err := ai18n.AgentReadDocument(topic)
	if err != nil {
		return usageError("agent-read", err.Error(), stderr)
	}
	if jsonOut {
		if err := writeJSON(stdout, doc); err != nil {
			_, _ = fmt.Fprintln(stderr, "ai18n:", err)
			return 1
		}
		return 0
	}
	content := doc.Content
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	_, _ = fmt.Fprint(stdout, content)
	return 0
}
