package mapper

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ApplicationScanner struct {
	detectors []Detector
}

func NewApplicationScanner() ApplicationScanner {
	return ApplicationScanner{
		detectors: []Detector{
			ManifestDetector{},
			ConfigDetector{},
			InfraDetector{},
			PatternDetector{},
		},
	}
}

func (s ApplicationScanner) Scan(rootPath string) ApplicationProfile {
	absPath, _ := filepath.Abs(rootPath)
	name := filepath.Base(absPath)
	profile := NewApplicationProfile(name, absPath)

	for _, detector := range s.detectors {
		detector.Detect(absPath, &profile)
	}
	s.finalize(&profile)
	return profile
}

func (s ApplicationScanner) finalize(profile *ApplicationProfile) {
	hasPattern := func(name string) bool {
		for _, pattern := range profile.Patterns {
			if pattern.Name == name {
				return true
			}
		}
		return false
	}

	if len(profile.Messaging) > 0 && !hasPattern("Event-Driven") {
		profile.AddPattern("Event-Driven", "medium", "Mensageria identificada no codigo/configuracao indica arquitetura orientada a eventos.")
	}
	if (contains(profile.DeploymentArtifacts, "Kubernetes") || contains(profile.RuntimeArtifacts, "Docker")) && !hasPattern("Microservices") {
		profile.AddPattern("Microservices", "medium", "Manifestos Kubernetes e artefatos de deploy sugerem servico distribuido.")
	}

	var summary []string
	if len(profile.Frameworks) > 0 {
		summary = append(summary, "frameworks="+strings.Join(profile.Frameworks, ", "))
	}
	if len(profile.Databases) > 0 {
		summary = append(summary, "databases="+strings.Join(profile.Databases, ", "))
	}
	if len(profile.Messaging) > 0 {
		summary = append(summary, "messaging="+strings.Join(profile.Messaging, ", "))
	}
	if len(summary) > 0 {
		profile.Metadata["summary"] = summary
	}
}

type PortfolioScanner struct {
	applicationScanner ApplicationScanner
}

func NewPortfolioScanner() PortfolioScanner {
	return PortfolioScanner{
		applicationScanner: NewApplicationScanner(),
	}
}

func (s PortfolioScanner) Scan(rootPath string) PortfolioReport {
	absPath, _ := filepath.Abs(rootPath)
	report := PortfolioReport{
		RootPath:     absPath,
		Applications: []ApplicationProfile{},
		Edges:        []ApplicationEdge{},
	}

	entries, err := os.ReadDir(absPath)
	if err != nil {
		return report
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		appPath := filepath.Join(absPath, entry.Name())
		if !looksLikeRepository(appPath) {
			continue
		}
		report.Applications = append(report.Applications, s.applicationScanner.Scan(appPath))
	}

	report.Edges = inferEdges(report.Applications)
	return report
}

func looksLikeRepository(appPath string) bool {
	for _, marker := range []string{"pom.xml", "build.gradle", "package.json", "requirements.txt", "pyproject.toml", "go.mod", "Cargo.toml", "Dockerfile", "docker-compose.yml"} {
		if _, err := os.Stat(filepath.Join(appPath, marker)); err == nil {
			return true
		}
	}

	found := false
	_ = filepath.WalkDir(appPath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if path != appPath {
				if _, skip := skippedDirNames[entry.Name()]; skip {
					return filepath.SkipDir
				}
			}
			return nil
		}
		for _, suffix := range []string{".java", ".py", ".js", ".ts", ".go", ".cs"} {
			if strings.HasSuffix(entry.Name(), suffix) {
				found = true
				return filepath.SkipAll
			}
		}
		return nil
	})
	return found
}

func inferEdges(applications []ApplicationProfile) []ApplicationEdge {
	lookup := map[string]string{}
	for _, profile := range applications {
		lookup[strings.ToLower(profile.ApplicationName)] = profile.ApplicationName
	}

	seen := map[string]struct{}{}
	edges := []ApplicationEdge{}
	for _, profile := range applications {
		items := append([]string{}, profile.Integrations...)
		items = append(items, profile.Dependencies...)
		for candidateLower, candidateName := range lookup {
			if candidateName == profile.ApplicationName {
				continue
			}
			for _, item := range items {
				if strings.Contains(strings.ToLower(item), candidateLower) {
					key := profile.ApplicationName + "|" + candidateName + "|" + item
					if _, ok := seen[key]; ok {
						continue
					}
					seen[key] = struct{}{}
					edges = append(edges, ApplicationEdge{
						Source:   profile.ApplicationName,
						Target:   candidateName,
						Relation: "integration",
						Evidence: item,
					})
				}
			}
		}
	}
	return edges
}

func contains(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}
