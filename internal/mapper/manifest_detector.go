package mapper

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type ManifestDetector struct{}

var fileLanguageHints = map[string]string{
	".py":    "Python",
	".js":    "JavaScript",
	".ts":    "TypeScript",
	".java":  "Java",
	".kt":    "Kotlin",
	".go":    "Go",
	".cs":    ".NET",
	".rb":    "Ruby",
	".php":   "PHP",
	".rs":    "Rust",
	".scala": "Scala",
}

var dependencyKeywords = map[string]map[string]string{
	"frameworks": {
		"spring-boot": "Spring Boot",
		"quarkus":     "Quarkus",
		"micronaut":   "Micronaut",
		"express":     "Express",
		"nestjs":      "NestJS",
		"fastify":     "Fastify",
		"django":      "Django",
		"flask":       "Flask",
		"fastapi":     "FastAPI",
		"sqlalchemy":  "SQLAlchemy",
		"reactor":     "Project Reactor",
		"mediatr":     "MediatR",
		"axon":        "Axon Framework",
		"masstransit": "MassTransit",
	},
	"databases": {
		"postgres":      "PostgreSQL",
		"mysql":         "MySQL",
		"mariadb":       "MariaDB",
		"oracle":        "Oracle",
		"mongodb":       "MongoDB",
		"cassandra":     "Cassandra",
		"redis":         "Redis",
		"dynamodb":      "DynamoDB",
		"elasticsearch": "Elasticsearch",
	},
	"messaging": {
		"kafka":    "Kafka",
		"rabbitmq": "RabbitMQ",
		"activemq": "ActiveMQ",
		"sqs":      "Amazon SQS",
		"sns":      "Amazon SNS",
		"pubsub":   "Google Pub/Sub",
		"nats":     "NATS",
	},
}

func (d ManifestDetector) Detect(rootPath string, profile *ApplicationProfile) {
	d.detectLanguages(rootPath, profile)
	d.inspectManifests(rootPath, profile)
}

func (d ManifestDetector) detectLanguages(rootPath string, profile *ApplicationProfile) {
	counts := map[string]int{}
	walkFiles(rootPath, func(path string, _ fs.DirEntry) {
		ext := strings.ToLower(filepath.Ext(path))
		if language, ok := fileLanguageHints[ext]; ok {
			counts[language]++
		}
	})

	type item struct {
		name  string
		count int
	}
	var items []item
	for name, count := range counts {
		items = append(items, item{name: name, count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].count == items[j].count {
			return items[i].name < items[j].name
		}
		return items[i].count > items[j].count
	})

	for _, item := range items {
		addUnique(&profile.Languages, item.name)
		profile.AddEvidence("language", rootPath, fmt.Sprintf("%s: %d arquivo(s)", item.name, item.count))
	}
}

func (d ManifestDetector) inspectManifests(rootPath string, profile *ApplicationProfile) {
	walkFiles(rootPath, func(path string, entry fs.DirEntry) {
		name := entry.Name()
		switch name {
		case "package.json", "composer.json":
			d.inspectPackageJSON(path, profile)
		case "pom.xml", "build.gradle", "build.gradle.kts", "requirements.txt", "pyproject.toml", "go.mod", "Cargo.toml", "Gemfile":
			d.inspectTextManifest(path, profile, "")
		default:
			if strings.HasSuffix(name, ".csproj") {
				d.inspectTextManifest(path, profile, ".NET SDK")
			}
		}
	})
}

func (d ManifestDetector) inspectPackageJSON(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	var payload map[string]any
	if err := json.Unmarshal(content, &payload); err != nil {
		return
	}

	addUnique(&profile.BuildTools, "npm")
	profile.AddEvidence("manifest", filePath, filepath.Base(filePath))

	var dependencies []string
	for _, section := range []string{"dependencies", "devDependencies", "peerDependencies"} {
		rawSection, ok := payload[section]
		if !ok {
			continue
		}
		typed, ok := rawSection.(map[string]any)
		if !ok {
			continue
		}
		for name := range typed {
			dependencies = append(dependencies, strings.ToLower(name))
		}
	}
	d.classifyDependencies(dependencies, filePath, profile)
}

func (d ManifestDetector) inspectTextManifest(filePath string, profile *ApplicationProfile, explicitTool string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	manifestName := filepath.Base(filePath)
	buildTool := explicitTool
	if buildTool == "" {
		buildTool = d.buildToolFor(manifestName)
	}
	addUnique(&profile.BuildTools, buildTool)
	profile.AddEvidence("manifest", filePath, manifestName)

	tokens := regexp.MustCompile(`[A-Za-z0-9._-]+`).FindAllString(strings.ToLower(string(content)), -1)
	d.classifyDependencies(tokens, filePath, profile)
}

func (d ManifestDetector) classifyDependencies(dependencies []string, source string, profile *ApplicationProfile) {
	for _, dependency := range dependencies {
		addUnique(&profile.Dependencies, dependency)
	}

	for category, mappings := range dependencyKeywords {
		for keyword, label := range mappings {
			for _, dependency := range dependencies {
				if strings.Contains(dependency, keyword) {
					switch category {
					case "frameworks":
						addUnique(&profile.Frameworks, label)
					case "databases":
						addUnique(&profile.Databases, label)
					case "messaging":
						addUnique(&profile.Messaging, label)
					}
					profile.AddEvidence(strings.TrimSuffix(category, "s"), source, label)
					break
				}
			}
		}
	}
}

func (d ManifestDetector) buildToolFor(manifestName string) string {
	mapping := map[string]string{
		"pom.xml":          "Maven",
		"build.gradle":     "Gradle",
		"build.gradle.kts": "Gradle",
		"requirements.txt": "pip",
		"pyproject.toml":   "pyproject",
		"go.mod":           "Go Modules",
		"Cargo.toml":       "Cargo",
		"Gemfile":          "Bundler",
		"composer.json":    "Composer",
	}
	return mapping[manifestName]
}
