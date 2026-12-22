package agent

import "strings"

// Tier: per-request.
type thinkSplitter struct {
    pending string
    state int
}

const (
    thinkOpen = "<think>"
    thinkClose = "</think>"
)

func (splitter *thinkSplitter) feed(text string) Delta {
    if splitter.state == 2 {
        return Delta{Text: text}
    }

    splitter.pending += text
    var delta Delta
    for {
        switch splitter.state {
        case 0:
            trimmed := strings.TrimLeft(splitter.pending, " \t\r\n")
            if trimmed == "" || strings.HasPrefix(thinkOpen, trimmed) {
                return delta
            }

            if strings.HasPrefix(trimmed, thinkOpen) {
                splitter.pending, splitter.state = trimmed[len(thinkOpen):], 1
                continue
            }

            delta.Text, splitter.pending, splitter.state = splitter.pending, "", 2
            return delta
        case 1:
            if index := strings.Index(splitter.pending, thinkClose); index >= 0 {
                delta.Reasoning += splitter.pending[:index]
                delta.Text = strings.TrimLeft(splitter.pending[index+len(thinkClose):], " \t\r\n")
                splitter.pending, splitter.state = "", 2
                return delta
            }

            keep := 0
            for overlap := len(thinkClose) - 1; overlap > 0; overlap-- {
                if strings.HasSuffix(splitter.pending, thinkClose[:overlap]) {
                    keep = overlap
                    break
                }
            }

            delta.Reasoning += splitter.pending[:len(splitter.pending)-keep]
            splitter.pending = splitter.pending[len(splitter.pending)-keep:]
            return delta
        default:
            return delta
        }
    }
}

func (splitter *thinkSplitter) flush() Delta {
    defer func() { splitter.pending = "" }()
    switch splitter.state {
    case 1:
        return Delta{Reasoning: splitter.pending}
    case 0:
        return Delta{Text: splitter.pending}
    }

    return Delta{}
}
