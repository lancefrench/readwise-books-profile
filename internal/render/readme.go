package render

import (
	"fmt"
	"strings"
)

// ReplaceSection replaces the content between <!-- TAG:START --> and <!-- TAG:END -->.
func ReplaceSection(content, tagName, replacement string) (string, error) {
	startMarker := fmt.Sprintf("<!-- %s:START -->", tagName)
	endMarker := fmt.Sprintf("<!-- %s:END -->", tagName)

	startIdx := strings.Index(content, startMarker)
	if startIdx == -1 {
		return "", fmt.Errorf("start marker %q not found", startMarker)
	}
	afterStart := startIdx + len(startMarker)

	endIdx := strings.Index(content[afterStart:], endMarker)
	if endIdx == -1 {
		return "", fmt.Errorf("end marker %q not found", endMarker)
	}
	endIdx += afterStart

	var sb strings.Builder
	sb.WriteString(content[:afterStart])
	sb.WriteString("\n")
	sb.WriteString(strings.TrimRight(replacement, "\n"))
	sb.WriteString("\n")
	sb.WriteString(content[endIdx:])
	return sb.String(), nil
}
