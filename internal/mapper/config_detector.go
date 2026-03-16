package mapper

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
)

type ConfigDetector struct{}

var databasePatterns = map[string]string{
	`jdbc:postgresql://`: "PostgreSQL",
	`jdbc:mysql://`:      "MySQL",
	`jdbc:oracle:`:       "Oracle",
	`mongodb://`:         "MongoDB",
	`redis://`:           "Redis",
	`cassandra`:          "Cassandra",
	`dynamodb`:           "DynamoDB",
}

var messagingPatterns = map[string]string{
	`kafka`:    "Kafka",
	`rabbitmq`: "RabbitMQ",
	`amqp`:     "AMQP",
	`activemq`: "ActiveMQ",
	`aws.sqs`:  "Amazon SQS",
	`aws.sns`:  "Amazon SNS",
	`topic`:    "Messaging Topic",
	`queue`:    "Messaging Queue",
}

var awsPatterns = map[string]string{
	`arn:aws:`:      "AWS",
	`amazonaws.com`: "AWS",
	`\bs3\b`:        "AWS",
	`\blambda\b`:    "AWS",
	`\bdynamodb\b`:  "AWS",
	`\bsqs\b`:       "AWS",
	`\bsns\b`:       "AWS",
	`\brds\b`:       "AWS",
}

var integrationPatterns = []*regexp.Regexp{
	regexp.MustCompile(`https?://[A-Za-z0-9._:/-]+`),
	regexp.MustCompile(`grpc://[A-Za-z0-9._:/-]+`),
}

func (d ConfigDetector) Detect(rootPath string, profile *ApplicationProfile) {
	walkFiles(rootPath, func(path string, entry fs.DirEntry) {
		if looksLikeConfig(entry.Name()) {
			d.inspectFile(path, profile)
		}
	})
}

func (d ConfigDetector) inspectFile(filePath string, profile *ApplicationProfile) {
	contentBytes, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	content := string(contentBytes)
	lowered := strings.ToLower(content)

	for pattern, label := range databasePatterns {
		if matched, _ := regexp.MatchString(pattern, lowered); matched {
			addUnique(&profile.Databases, label)
			profile.AddEvidence("database", filePath, label)
		}
	}
	for pattern, label := range messagingPatterns {
		if matched, _ := regexp.MatchString(pattern, lowered); matched {
			addUnique(&profile.Messaging, label)
			profile.AddEvidence("messaging", filePath, label)
		}
	}
	for pattern, label := range awsPatterns {
		if matched, _ := regexp.MatchString(pattern, lowered); matched {
			addUnique(&profile.CloudProviders, label)
			profile.AddEvidence("cloud", filePath, label)
		}
	}
	for _, rx := range integrationPatterns {
		for _, integration := range rx.FindAllString(content, -1) {
			addUnique(&profile.Integrations, integration)
			profile.AddEvidence("integration", filePath, integration)
		}
	}
}
