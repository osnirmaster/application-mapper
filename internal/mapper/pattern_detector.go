package mapper

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

type PatternDetector struct{}

type patternIndicator struct {
	tag   string
	regex *regexp.Regexp
}

var patternIndicators = map[string][]patternIndicator{
	"CQRS": {
		{tag: "command", regex: regexp.MustCompile(`\bcommandhandler\b`)},
		{tag: "query", regex: regexp.MustCompile(`\bqueryhandler\b`)},
		{tag: "command", regex: regexp.MustCompile(`\b[a-z]+command\b`)},
		{tag: "query", regex: regexp.MustCompile(`\b[a-z]+query\b`)},
		{tag: "framework", regex: regexp.MustCompile(`\bmediatr\b`)},
		{tag: "framework", regex: regexp.MustCompile(`\baxon\b`)},
	},
	"Saga": {
		{tag: "saga", regex: regexp.MustCompile(`\bsaga(state|instance)?\b`)},
		{tag: "flow", regex: regexp.MustCompile(`\bchoreography\b`)},
		{tag: "flow", regex: regexp.MustCompile(`\borchestration\b`)},
		{tag: "compensation", regex: regexp.MustCompile(`\bcompensat[a-z]*\b`)},
		{tag: "framework", regex: regexp.MustCompile(`\bmasstransit\b`)},
		{tag: "framework", regex: regexp.MustCompile(`\bnservicebus\b`)},
	},
	"Event-Driven": {
		{tag: "event", regex: regexp.MustCompile(`\beventpublisher\b`)},
		{tag: "event", regex: regexp.MustCompile(`\beventhandler\b`)},
		{tag: "event", regex: regexp.MustCompile(`\bdomainevent\b`)},
		{tag: "event", regex: regexp.MustCompile(`\boutbox\b`)},
		{tag: "broker", regex: regexp.MustCompile(`\bkafka\b`)},
		{tag: "broker", regex: regexp.MustCompile(`\bmessagebroker\b`)},
		{tag: "event", regex: regexp.MustCompile(`\bpublish[a-z]*event\b`)},
	},
	"Microservices": {
		{tag: "infra", regex: regexp.MustCompile(`\bservice discovery\b`)},
		{tag: "infra", regex: regexp.MustCompile(`\bapi gateway\b`)},
		{tag: "infra", regex: regexp.MustCompile(`\bsidecar\b`)},
		{tag: "infra", regex: regexp.MustCompile(`\bhelm\b`)},
		{tag: "infra", regex: regexp.MustCompile(`\bservice mesh\b`)},
		{tag: "infra", regex: regexp.MustCompile(`\bdistributed service\b`)},
	},
}

func (d PatternDetector) Detect(rootPath string, profile *ApplicationProfile) {
	fileIndicators := map[string]map[string][]string{}
	evidenceSources := map[string][]string{}
	for name := range patternIndicators {
		fileIndicators[name] = map[string][]string{}
		evidenceSources[name] = []string{}
	}

	walkFiles(rootPath, func(path string, entry fs.DirEntry) {
		if !d.looksRelevant(entry.Name()) {
			return
		}
		contentBytes, err := os.ReadFile(path)
		if err != nil {
			return
		}
		content := strings.ToLower(string(contentBytes))
		if d.shouldSkipFile(path, content) {
			return
		}

		for patternName, rules := range patternIndicators {
			matchedTags := []string{}
			for _, rule := range rules {
				if rule.regex.MatchString(content) && !contains(matchedTags, rule.tag) {
					matchedTags = append(matchedTags, rule.tag)
				}
			}
			if len(matchedTags) == 0 {
				continue
			}
			fileIndicators[patternName][path] = matchedTags
			if len(evidenceSources[patternName]) < 3 {
				evidenceSources[patternName] = append(evidenceSources[patternName], path)
			}
		}
	})

	for patternName, match := range d.evaluatePatterns(fileIndicators) {
		if match.Confidence == "" {
			continue
		}
		rationale := match.Rationale
		if len(evidenceSources[patternName]) > 0 {
			rationale = fmt.Sprintf("%s em %s", rationale, strings.Join(evidenceSources[patternName], ", "))
		}
		profile.AddPattern(patternName, match.Confidence, rationale)
		profile.AddEvidence("pattern", rootPath, fmt.Sprintf("%s (%s)", patternName, match.Confidence))
	}
}

func (d PatternDetector) looksRelevant(filename string) bool {
	lower := strings.ToLower(filename)
	for _, suffix := range []string{".java", ".kt", ".cs", ".py", ".js", ".ts", ".go", ".rb", ".yaml", ".yml", ".json", ".xml"} {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}
	return false
}

func (d PatternDetector) shouldSkipFile(path, content string) bool {
	lowerPath := strings.ToLower(path)
	for _, marker := range []string{"detector", "rule", "rules", "matcher", "_test.go"} {
		if strings.Contains(lowerPath, marker) {
			return true
		}
	}

	lowerContent := strings.ToLower(content)
	for _, marker := range []string{"regexp.mustcompile", "patternindicators", "dependencykeywords"} {
		if strings.Contains(lowerContent, marker) {
			return true
		}
	}
	return false
}

func (d PatternDetector) evaluatePatterns(fileIndicators map[string]map[string][]string) map[string]PatternMatch {
	result := map[string]PatternMatch{}

	for patternName, files := range fileIndicators {
		totalMatches := 0
		tagSet := map[string]struct{}{}
		for _, tags := range files {
			totalMatches += len(tags)
			for _, tag := range tags {
				tagSet[tag] = struct{}{}
			}
		}

		switch patternName {
		case "CQRS":
			_, hasCommand := tagSet["command"]
			_, hasQuery := tagSet["query"]
			_, hasFramework := tagSet["framework"]
			if hasFramework || (hasCommand && hasQuery) {
				result[patternName] = PatternMatch{
					Name:       patternName,
					Confidence: confidence(totalMatches, len(files)),
					Rationale:  fmt.Sprintf("%d indicador(es) consistentes de CQRS", totalMatches),
				}
			}
		case "Saga":
			_, hasSaga := tagSet["saga"]
			_, hasFlow := tagSet["flow"]
			_, hasCompensation := tagSet["compensation"]
			_, hasFramework := tagSet["framework"]
			if hasSaga || hasFramework || (hasFlow && hasCompensation) {
				result[patternName] = PatternMatch{
					Name:       patternName,
					Confidence: confidence(totalMatches, len(files)),
					Rationale:  fmt.Sprintf("%d indicador(es) consistentes de Saga", totalMatches),
				}
			}
		case "Event-Driven":
			_, hasEvent := tagSet["event"]
			_, hasBroker := tagSet["broker"]
			if (hasEvent && hasBroker) || totalMatches >= 2 {
				result[patternName] = PatternMatch{
					Name:       patternName,
					Confidence: confidence(totalMatches, len(files)),
					Rationale:  fmt.Sprintf("%d indicador(es) consistentes de eventos", totalMatches),
				}
			}
		case "Microservices":
			if totalMatches >= 2 {
				result[patternName] = PatternMatch{
					Name:       patternName,
					Confidence: confidence(totalMatches, len(files)),
					Rationale:  fmt.Sprintf("%d indicador(es) consistentes de servicos distribuidos", totalMatches),
				}
			}
		}
	}

	return result
}

func confidence(totalMatches, fileCount int) string {
	if totalMatches >= 3 || fileCount >= 2 {
		return "high"
	}
	return "medium"
}
