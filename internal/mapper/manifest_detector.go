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
		"gin":         "Gin",
		"echo":        "Echo",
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
		case "pom.xml":
			d.inspectPomXML(path, profile)
		case "build.gradle", "build.gradle.kts":
			d.inspectGradle(path, profile)
		case "package.json":
			d.inspectPackageJSON(path, profile)
		case "composer.json":
			d.inspectComposerJSON(path, profile)
		case "requirements.txt":
			d.inspectRequirements(path, profile)
		case "pyproject.toml":
			d.inspectPyProject(path, profile)
		case "go.mod":
			d.inspectGoMod(path, profile)
		case "Cargo.toml":
			d.inspectCargo(path, profile)
		case "Gemfile":
			d.inspectGemfile(path, profile)
		default:
			if strings.HasSuffix(name, ".csproj") {
				d.inspectCsproj(path, profile)
			}
		}
	})
}

func (d ManifestDetector) inspectPomXML(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	addUnique(&profile.BuildTools, "Maven")
	profile.AddEvidence("manifest", filePath, "pom.xml")

	for _, match := range regexp.MustCompile(`(?s)<dependency>.*?<groupId>([^<]+)</groupId>.*?<artifactId>([^<]+)</artifactId>`).FindAllStringSubmatch(text, -1) {
		if len(match) < 3 {
			continue
		}
		dependency := strings.ToLower(match[1] + ":" + match[2])
		addUniqueMetadata(profile, "manifest.maven.dependencies", dependency)
		d.classifyDependencies([]string{dependency}, filePath, profile)
	}
}

func (d ManifestDetector) inspectGradle(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	addUnique(&profile.BuildTools, "Gradle")
	profile.AddEvidence("manifest", filePath, filepath.Base(filePath))

	for _, match := range regexp.MustCompile(`['"]([A-Za-z0-9._-]+:[A-Za-z0-9._-]+(?::[A-Za-z0-9._${}-]+)?)['"]`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		dependency := strings.ToLower(match[1])
		addUniqueMetadata(profile, "manifest.gradle.dependencies", dependency)
		d.classifyDependencies([]string{dependency}, filePath, profile)
	}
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
	profile.AddEvidence("manifest", filePath, "package.json")

	if name, ok := payload["name"].(string); ok {
		addUniqueMetadata(profile, "manifest.npm.package_names", name)
	}
	if scripts, ok := payload["scripts"].(map[string]any); ok {
		for scriptName := range scripts {
			addUniqueMetadata(profile, "manifest.npm.scripts", scriptName)
		}
	}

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
			dependency := strings.ToLower(name)
			dependencies = append(dependencies, dependency)
			addUniqueMetadata(profile, "manifest.npm.dependencies", dependency)
		}
	}
	d.classifyDependencies(dependencies, filePath, profile)
}

func (d ManifestDetector) inspectComposerJSON(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	var payload map[string]any
	if err := json.Unmarshal(content, &payload); err != nil {
		return
	}

	addUnique(&profile.BuildTools, "Composer")
	profile.AddEvidence("manifest", filePath, "composer.json")

	var dependencies []string
	for _, section := range []string{"require", "require-dev"} {
		rawSection, ok := payload[section]
		if !ok {
			continue
		}
		typed, ok := rawSection.(map[string]any)
		if !ok {
			continue
		}
		for name := range typed {
			dependency := strings.ToLower(name)
			dependencies = append(dependencies, dependency)
			addUniqueMetadata(profile, "manifest.composer.dependencies", dependency)
		}
	}
	d.classifyDependencies(dependencies, filePath, profile)
}

func (d ManifestDetector) inspectRequirements(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	addUnique(&profile.BuildTools, "pip")
	profile.AddEvidence("manifest", filePath, "requirements.txt")

	var dependencies []string
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name := regexp.MustCompile(`[<>=!~\[]`).Split(line, 2)[0]
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			continue
		}
		dependencies = append(dependencies, name)
		addUniqueMetadata(profile, "manifest.python.dependencies", name)
	}
	d.classifyDependencies(dependencies, filePath, profile)
}

func (d ManifestDetector) inspectPyProject(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	addUnique(&profile.BuildTools, "pyproject")
	profile.AddEvidence("manifest", filePath, "pyproject.toml")

	for _, match := range regexp.MustCompile(`(?m)^\s*dependencies\s*=\s*\[(.*?)\]`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		for _, item := range regexp.MustCompile(`["']([^"']+)["']`).FindAllStringSubmatch(match[1], -1) {
			if len(item) < 2 {
				continue
			}
			dependency := strings.ToLower(regexp.MustCompile(`[<>=!~\[]`).Split(item[1], 2)[0])
			addUniqueMetadata(profile, "manifest.python.dependencies", dependency)
			d.classifyDependencies([]string{dependency}, filePath, profile)
		}
	}
}

func (d ManifestDetector) inspectGoMod(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	addUnique(&profile.BuildTools, "Go Modules")
	profile.AddEvidence("manifest", filePath, "go.mod")

	moduleMatch := regexp.MustCompile(`(?m)^module\s+([^\s]+)`).FindStringSubmatch(text)
	if len(moduleMatch) > 1 {
		addUniqueMetadata(profile, "manifest.go.modules", moduleMatch[1])
	}

	for _, match := range regexp.MustCompile(`(?m)^\s*require\s+([^\s]+)`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		dependency := strings.ToLower(match[1])
		addUniqueMetadata(profile, "manifest.go.dependencies", dependency)
		d.classifyDependencies([]string{dependency}, filePath, profile)
	}
	for _, match := range regexp.MustCompile(`(?m)^\s*([^\s]+)\s+v[0-9]`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 || strings.HasPrefix(match[1], "module") || strings.HasPrefix(match[1], "go") {
			continue
		}
		dependency := strings.ToLower(match[1])
		addUniqueMetadata(profile, "manifest.go.dependencies", dependency)
		d.classifyDependencies([]string{dependency}, filePath, profile)
	}
}

func (d ManifestDetector) inspectCargo(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	addUnique(&profile.BuildTools, "Cargo")
	profile.AddEvidence("manifest", filePath, "Cargo.toml")

	for _, match := range regexp.MustCompile(`(?m)^([A-Za-z0-9_-]+)\s*=\s*["{]`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		dependency := strings.ToLower(match[1])
		if dependency == "name" || dependency == "version" || dependency == "edition" {
			continue
		}
		addUniqueMetadata(profile, "manifest.rust.dependencies", dependency)
		d.classifyDependencies([]string{dependency}, filePath, profile)
	}
}

func (d ManifestDetector) inspectGemfile(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	addUnique(&profile.BuildTools, "Bundler")
	profile.AddEvidence("manifest", filePath, "Gemfile")

	for _, match := range regexp.MustCompile(`(?m)^\s*gem\s+["']([^"']+)["']`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		dependency := strings.ToLower(match[1])
		addUniqueMetadata(profile, "manifest.ruby.dependencies", dependency)
		d.classifyDependencies([]string{dependency}, filePath, profile)
	}
}

func (d ManifestDetector) inspectCsproj(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	addUnique(&profile.BuildTools, ".NET SDK")
	profile.AddEvidence("manifest", filePath, filepath.Base(filePath))

	for _, match := range regexp.MustCompile(`(?i)<PackageReference[^>]*Include="([^"]+)"`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		dependency := strings.ToLower(match[1])
		addUniqueMetadata(profile, "manifest.dotnet.dependencies", dependency)
		d.classifyDependencies([]string{dependency}, filePath, profile)
	}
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
