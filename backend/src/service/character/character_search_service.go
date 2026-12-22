package charactersvc

import (
    "strings"
)

const MaxFilterTags = 10

func ParseTags(raw ...string) []string {
    seen := map[string]bool{}
    var output []string
    for _, rawTags := range raw {
        for _, tag := range strings.Split(rawTags, ",") {
            tag = strings.Join(strings.Fields(tag), " ")
            key := strings.ToLower(tag)
            if tag == "" || seen[key] || len(output) >= MaxFilterTags {
                continue
            }

            seen[key] = true
            output = append(output, tag)
        }
    }

    return output
}

func NormalizeQuery(query string) string {
    query = strings.Join(strings.Fields(query), " ")
    if runes := []rune(query); len(runes) > 100 {
        query = string(runes[:100])
    }

    return query
}
