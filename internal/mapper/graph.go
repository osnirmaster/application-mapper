package mapper

import (
	"fmt"
	"sort"
	"strings"
)

func RenderPortfolioMermaid(report PortfolioReport) string {
	lines := []string{"graph LR"}
	seenNodes := map[string]struct{}{}

	for _, app := range report.Applications {
		id := mermaidID(app.ApplicationName)
		if _, ok := seenNodes[id]; ok {
			continue
		}
		seenNodes[id] = struct{}{}
		lines = append(lines, fmt.Sprintf(`  %s["%s"]`, id, app.ApplicationName))
	}

	sort.Slice(report.Edges, func(i, j int) bool {
		if report.Edges[i].Source == report.Edges[j].Source {
			return report.Edges[i].Target < report.Edges[j].Target
		}
		return report.Edges[i].Source < report.Edges[j].Source
	})

	for _, edge := range report.Edges {
		lines = append(
			lines,
			fmt.Sprintf(`  %s -->|%s| %s`, mermaidID(edge.Source), edge.Relation, mermaidID(edge.Target)),
		)
	}

	return strings.Join(lines, "\n") + "\n"
}

func mermaidID(name string) string {
	replacer := strings.NewReplacer("-", "_", ".", "_", " ", "_", "/", "_")
	return replacer.Replace(strings.ToLower(name))
}
