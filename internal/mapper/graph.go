package mapper

import (
	"encoding/json"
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

func BuildArchitectureGraph(report PortfolioReport) ArchitectureGraph {
	nodeMap := map[string]GraphNode{}
	edgeMap := map[string]GraphEdge{}

	addNode := func(node GraphNode) {
		if _, exists := nodeMap[node.ID]; exists {
			return
		}
		nodeMap[node.ID] = node
	}
	addEdge := func(edge GraphEdge) {
		key := edge.Source + "|" + edge.Type + "|" + edge.Target
		if _, exists := edgeMap[key]; exists {
			return
		}
		edgeMap[key] = edge
	}

	for _, app := range report.Applications {
		appNodeID := graphID("application", app.ApplicationName)
		addNode(GraphNode{
			ID:    appNodeID,
			Label: app.ApplicationName,
			Type:  "Application",
			Properties: map[string]string{
				"root_path": app.RootPath,
			},
		})

		for _, language := range app.Languages {
			targetID := graphID("language", language)
			addNode(GraphNode{ID: targetID, Label: language, Type: "Language"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "USES_LANGUAGE"})
		}
		for _, framework := range app.Frameworks {
			targetID := graphID("framework", framework)
			addNode(GraphNode{ID: targetID, Label: framework, Type: "Framework"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "USES_FRAMEWORK"})
		}
		for _, buildTool := range app.BuildTools {
			targetID := graphID("build_tool", buildTool)
			addNode(GraphNode{ID: targetID, Label: buildTool, Type: "BuildTool"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "USES_BUILD_TOOL"})
		}
		for _, database := range app.Databases {
			targetID := graphID("database", database)
			addNode(GraphNode{ID: targetID, Label: database, Type: "Database"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "USES_DATABASE"})
		}
		for _, messaging := range app.Messaging {
			targetID := graphID("messaging", messaging)
			addNode(GraphNode{ID: targetID, Label: messaging, Type: "Messaging"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "USES_MESSAGING"})
		}
		for _, provider := range app.CloudProviders {
			targetID := graphID("cloud", provider)
			addNode(GraphNode{ID: targetID, Label: provider, Type: "CloudProvider"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "HOSTED_ON"})
		}
		for _, artifact := range app.RuntimeArtifacts {
			targetID := graphID("runtime", artifact)
			addNode(GraphNode{ID: targetID, Label: artifact, Type: "RuntimeArtifact"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "USES_RUNTIME"})
		}
		for _, artifact := range app.DeploymentArtifacts {
			targetID := graphID("deployment", artifact)
			addNode(GraphNode{ID: targetID, Label: artifact, Type: "DeploymentArtifact"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "DEPLOYED_WITH"})
		}
		for _, pattern := range app.Patterns {
			targetID := graphID("pattern", pattern.Name)
			addNode(GraphNode{
				ID:    targetID,
				Label: pattern.Name,
				Type:  "Pattern",
				Properties: map[string]string{
					"confidence": pattern.Confidence,
				},
			})
			addEdge(GraphEdge{
				Source: appNodeID,
				Target: targetID,
				Type:   "IMPLEMENTS_PATTERN",
				Properties: map[string]string{
					"confidence": pattern.Confidence,
				},
			})
		}
		for _, integration := range app.Integrations {
			targetID := graphID("integration", integration)
			addNode(GraphNode{ID: targetID, Label: integration, Type: "Integration"})
			addEdge(GraphEdge{Source: appNodeID, Target: targetID, Type: "INTEGRATES_WITH"})
		}
	}

	for _, edge := range report.Edges {
		addEdge(GraphEdge{
			Source: graphID("application", edge.Source),
			Target: graphID("application", edge.Target),
			Type:   strings.ToUpper(edge.Relation),
			Properties: map[string]string{
				"evidence": edge.Evidence,
			},
		})
	}

	graph := ArchitectureGraph{
		Nodes: make([]GraphNode, 0, len(nodeMap)),
		Edges: make([]GraphEdge, 0, len(edgeMap)),
	}
	for _, node := range nodeMap {
		graph.Nodes = append(graph.Nodes, node)
	}
	for _, edge := range edgeMap {
		graph.Edges = append(graph.Edges, edge)
	}

	sort.Slice(graph.Nodes, func(i, j int) bool { return graph.Nodes[i].ID < graph.Nodes[j].ID })
	sort.Slice(graph.Edges, func(i, j int) bool {
		if graph.Edges[i].Source == graph.Edges[j].Source {
			if graph.Edges[i].Type == graph.Edges[j].Type {
				return graph.Edges[i].Target < graph.Edges[j].Target
			}
			return graph.Edges[i].Type < graph.Edges[j].Type
		}
		return graph.Edges[i].Source < graph.Edges[j].Source
	})
	return graph
}

func RenderArchitectureGraphJSON(graph ArchitectureGraph) ([]byte, error) {
	return json.MarshalIndent(graph, "", "  ")
}

func RenderArchitectureGraphCypher(graph ArchitectureGraph) string {
	lines := []string{}
	for _, node := range graph.Nodes {
		properties := renderCypherProperties(withBaseProperties(node.Properties, map[string]string{
			"id":    node.ID,
			"label": node.Label,
			"type":  node.Type,
		}))
		lines = append(lines, fmt.Sprintf("MERGE (n:%s %s);", cypherLabel(node.Type), properties))
	}
	for _, edge := range graph.Edges {
		props := renderCypherProperties(edge.Properties)
		if props == "" {
			lines = append(lines, fmt.Sprintf(
				"MATCH (a {id: %q}), (b {id: %q}) MERGE (a)-[:%s]->(b);",
				edge.Source, edge.Target, cypherLabel(edge.Type),
			))
			continue
		}
		lines = append(lines, fmt.Sprintf(
			"MATCH (a {id: %q}), (b {id: %q}) MERGE (a)-[r:%s]->(b) SET r += %s;",
			edge.Source, edge.Target, cypherLabel(edge.Type), props,
		))
	}
	return strings.Join(lines, "\n") + "\n"
}

func graphID(kind, name string) string {
	return kind + ":" + strings.ToLower(name)
}

func cypherLabel(label string) string {
	replacer := strings.NewReplacer("-", "_", " ", "_", ".", "_", "/", "_", ":", "_")
	return strings.ToUpper(replacer.Replace(label))
}

func withBaseProperties(properties map[string]string, base map[string]string) map[string]string {
	combined := map[string]string{}
	for key, value := range base {
		combined[key] = value
	}
	for key, value := range properties {
		combined[key] = value
	}
	return combined
}

func renderCypherProperties(properties map[string]string) string {
	if len(properties) == 0 {
		return ""
	}
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s: %q", key, properties[key]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
