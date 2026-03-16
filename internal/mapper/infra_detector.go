package mapper

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type InfraDetector struct{}

func (d InfraDetector) Detect(rootPath string, profile *ApplicationProfile) {
	walkFiles(rootPath, func(path string, entry fs.DirEntry) {
		lower := strings.ToLower(entry.Name())
		switch {
		case lower == "dockerfile":
			addUnique(&profile.RuntimeArtifacts, "Docker")
			profile.AddEvidence("runtime", path, "Dockerfile")
			d.inspectResources(path, profile, nil)
		case lower == "docker-compose.yml" || lower == "docker-compose.yaml":
			addUnique(&profile.DeploymentArtifacts, "Docker Compose")
			profile.AddEvidence("deployment", path, lower)
			d.inspectDockerCompose(path, profile)
			d.inspectResources(path, profile, nil)
		case strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml"):
			d.inspectKubernetes(path, profile)
			d.inspectHelm(path, profile)
		case strings.HasSuffix(lower, ".tf"):
			addUnique(&profile.DeploymentArtifacts, "Terraform")
			profile.AddEvidence("deployment", path, "Terraform")
			d.inspectTerraform(path, profile)
			d.inspectResources(path, profile, nil)
		case strings.HasSuffix(lower, ".template") || strings.HasSuffix(lower, ".cfn.json") || strings.HasSuffix(lower, ".cfn.yaml"):
			addUnique(&profile.DeploymentArtifacts, "CloudFormation")
			profile.AddEvidence("deployment", path, "CloudFormation")
			d.inspectResources(path, profile, nil)
		}
	})
}

func (d InfraDetector) inspectKubernetes(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	lowered := strings.ToLower(string(content))
	if strings.Contains(lowered, "kind:") && (strings.Contains(lowered, "deployment") || strings.Contains(lowered, "statefulset") || strings.Contains(lowered, "daemonset")) {
		addUnique(&profile.DeploymentArtifacts, "Kubernetes")
		profile.AddEvidence("deployment", filePath, "Kubernetes manifest")
		d.inspectResources(filePath, profile, content)
	}
}

func (d InfraDetector) inspectDockerCompose(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)

	serviceNames := regexp.MustCompile(`(?m)^  ([A-Za-z0-9._-]+):\s*$`).FindAllStringSubmatch(text, -1)
	for _, match := range serviceNames {
		if len(match) < 2 {
			continue
		}
		serviceName := match[1]
		addUniqueMetadata(profile, "docker_compose.services", serviceName)
		profile.AddEvidence("compose-service", filePath, serviceName)
	}

	images := regexp.MustCompile(`(?m)^\s*image:\s*["']?([A-Za-z0-9./:_-]+)["']?\s*$`).FindAllStringSubmatch(text, -1)
	for _, match := range images {
		if len(match) < 2 {
			continue
		}
		image := match[1]
		addUniqueMetadata(profile, "docker_compose.images", image)
		profile.AddEvidence("compose-image", filePath, image)
	}

	ports := regexp.MustCompile(`(?m)^\s*-\s*["']?([0-9]+:[0-9]+)["']?\s*$`).FindAllStringSubmatch(text, -1)
	for _, match := range ports {
		if len(match) < 2 {
			continue
		}
		port := match[1]
		addUniqueMetadata(profile, "docker_compose.ports", port)
		profile.AddEvidence("compose-port", filePath, port)
	}

	for _, keyword := range []struct {
		token string
		label string
	}{
		{token: "postgres", label: "PostgreSQL"},
		{token: "mysql", label: "MySQL"},
		{token: "mongo", label: "MongoDB"},
		{token: "redis", label: "Redis"},
		{token: "kafka", label: "Kafka"},
		{token: "rabbitmq", label: "RabbitMQ"},
	} {
		if strings.Contains(strings.ToLower(text), keyword.token) {
			switch keyword.label {
			case "Kafka", "RabbitMQ":
				addUnique(&profile.Messaging, keyword.label)
			default:
				addUnique(&profile.Databases, keyword.label)
			}
			profile.AddEvidence("compose-runtime", filePath, keyword.label)
		}
	}
}

func (d InfraDetector) inspectHelm(filePath string, profile *ApplicationProfile) {
	base := strings.ToLower(filepath.Base(filePath))
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	lowered := strings.ToLower(text)

	if base == "chart.yaml" || strings.Contains(lowered, "helm.sh/chart") || strings.Contains(lowered, "{{ .values") || strings.Contains(lowered, "{{- if .values") {
		addUnique(&profile.DeploymentArtifacts, "Helm")
		profile.AddEvidence("deployment", filePath, "Helm")
	}

	if base == "chart.yaml" {
		for _, match := range regexp.MustCompile(`(?m)^name:\s*["']?([A-Za-z0-9._-]+)["']?\s*$`).FindAllStringSubmatch(text, -1) {
			if len(match) > 1 {
				addUniqueMetadata(profile, "helm.charts", match[1])
				profile.AddEvidence("helm-chart", filePath, match[1])
			}
		}
		for _, match := range regexp.MustCompile(`(?m)^version:\s*["']?([A-Za-z0-9._-]+)["']?\s*$`).FindAllStringSubmatch(text, -1) {
			if len(match) > 1 {
				addUniqueMetadata(profile, "helm.chart_versions", match[1])
				profile.AddEvidence("helm-version", filePath, match[1])
			}
		}
	}

	if base == "values.yaml" || base == "values.yml" {
		for _, match := range regexp.MustCompile(`(?m)^\s*repository:\s*["']?([A-Za-z0-9./:_-]+)["']?\s*$`).FindAllStringSubmatch(text, -1) {
			if len(match) > 1 {
				addUniqueMetadata(profile, "helm.repositories", match[1])
				profile.AddEvidence("helm-repository", filePath, match[1])
			}
		}
		for _, match := range regexp.MustCompile(`(?m)^\s*tag:\s*["']?([A-Za-z0-9._-]+)["']?\s*$`).FindAllStringSubmatch(text, -1) {
			if len(match) > 1 {
				addUniqueMetadata(profile, "helm.tags", match[1])
				profile.AddEvidence("helm-tag", filePath, match[1])
			}
		}
	}

	if strings.Contains(lowered, "ingress:") {
		addUniqueMetadata(profile, "helm.features", "ingress")
	}
	if strings.Contains(lowered, "autoscaling:") || strings.Contains(lowered, "hpa") {
		addUniqueMetadata(profile, "helm.features", "autoscaling")
	}
	d.inspectResources(filePath, profile, content)
}

func (d InfraDetector) inspectTerraform(filePath string, profile *ApplicationProfile) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	text := string(content)
	lowered := strings.ToLower(text)

	if strings.Contains(lowered, `provider "aws"`) {
		addUnique(&profile.CloudProviders, "AWS")
		profile.AddEvidence("terraform-provider", filePath, "AWS")
	}

	for _, match := range regexp.MustCompile(`(?m)provider\s+"([A-Za-z0-9_-]+)"`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		addUniqueMetadata(profile, "terraform.providers", match[1])
		profile.AddEvidence("terraform-provider", filePath, match[1])
	}

	for _, match := range regexp.MustCompile(`(?m)module\s+"([A-Za-z0-9_-]+)"`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		addUniqueMetadata(profile, "terraform.modules", match[1])
		profile.AddEvidence("terraform-module", filePath, match[1])
	}

	for _, match := range regexp.MustCompile(`(?m)resource\s+"([A-Za-z0-9_-]+)"\s+"([A-Za-z0-9_-]+)"`).FindAllStringSubmatch(text, -1) {
		if len(match) < 3 {
			continue
		}
		resourceType := match[1]
		resourceName := match[2]
		addUniqueMetadata(profile, "terraform.resources", resourceType)
		profile.AddEvidence("terraform-resource", filePath, resourceType+"."+resourceName)
		d.classifyTerraformResource(resourceType, filePath, profile)
	}

	for _, match := range regexp.MustCompile(`(?m)source\s*=\s*"([^"]+)"`).FindAllStringSubmatch(text, -1) {
		if len(match) < 2 {
			continue
		}
		addUniqueMetadata(profile, "terraform.sources", match[1])
		profile.AddEvidence("terraform-source", filePath, match[1])
	}
}

func (d InfraDetector) classifyTerraformResource(resourceType, filePath string, profile *ApplicationProfile) {
	switch {
	case resourceType == "aws_dynamodb_table":
		addUnique(&profile.Databases, "DynamoDB")
		addUniqueMetadata(profile, "terraform.aws.database_services", "DynamoDB")
		profile.AddEvidence("database", filePath, "DynamoDB")
	case strings.HasPrefix(resourceType, "aws_db_"), resourceType == "aws_rds_cluster", resourceType == "aws_rds_cluster_instance":
		addUnique(&profile.Databases, "RDS")
		addUniqueMetadata(profile, "terraform.aws.database_services", "RDS")
		profile.AddEvidence("database", filePath, resourceType)
	case resourceType == "aws_docdb_cluster" || resourceType == "aws_docdb_cluster_instance":
		addUnique(&profile.Databases, "DocumentDB")
		addUniqueMetadata(profile, "terraform.aws.database_services", "DocumentDB")
		profile.AddEvidence("database", filePath, "DocumentDB")
	case resourceType == "aws_opensearch_domain" || resourceType == "aws_elasticsearch_domain":
		addUnique(&profile.Databases, "OpenSearch")
		addUniqueMetadata(profile, "terraform.aws.database_services", "OpenSearch")
		profile.AddEvidence("database", filePath, "OpenSearch")
	case resourceType == "aws_redshift_cluster":
		addUnique(&profile.Databases, "Redshift")
		addUniqueMetadata(profile, "terraform.aws.database_services", "Redshift")
		profile.AddEvidence("database", filePath, "Redshift")
	case resourceType == "aws_neptune_cluster" || resourceType == "aws_neptune_cluster_instance":
		addUnique(&profile.Databases, "Neptune")
		addUniqueMetadata(profile, "terraform.aws.database_services", "Neptune")
		profile.AddEvidence("database", filePath, "Neptune")
	case resourceType == "aws_msk_cluster" || resourceType == "aws_msk_serverless_cluster":
		addUnique(&profile.Messaging, "Kafka")
		addUniqueMetadata(profile, "terraform.aws.messaging_services", "MSK")
		profile.AddEvidence("messaging", filePath, "Kafka")
	case resourceType == "aws_sqs_queue":
		addUnique(&profile.Messaging, "Amazon SQS")
		addUniqueMetadata(profile, "terraform.aws.messaging_services", "SQS")
		profile.AddEvidence("messaging", filePath, "Amazon SQS")
	case resourceType == "aws_sns_topic":
		addUnique(&profile.Messaging, "Amazon SNS")
		addUniqueMetadata(profile, "terraform.aws.messaging_services", "SNS")
		profile.AddEvidence("messaging", filePath, "Amazon SNS")
	case resourceType == "aws_mq_broker":
		addUnique(&profile.Messaging, "Amazon MQ")
		addUniqueMetadata(profile, "terraform.aws.messaging_services", "Amazon MQ")
		profile.AddEvidence("messaging", filePath, "Amazon MQ")
	case resourceType == "aws_eventbridge_bus" || resourceType == "aws_cloudwatch_event_bus" || resourceType == "aws_cloudwatch_event_rule":
		addUnique(&profile.Messaging, "EventBridge")
		addUniqueMetadata(profile, "terraform.aws.messaging_services", "EventBridge")
		profile.AddEvidence("messaging", filePath, "EventBridge")
	case resourceType == "aws_elasticache_cluster" || resourceType == "aws_elasticache_replication_group":
		addUnique(&profile.Databases, "Redis")
		addUniqueMetadata(profile, "terraform.aws.database_services", "ElastiCache")
		profile.AddEvidence("database", filePath, "Redis")
	case resourceType == "aws_eks_cluster" || resourceType == "aws_eks_node_group" || resourceType == "aws_ecs_cluster" || resourceType == "aws_ecs_service" || resourceType == "aws_ecs_task_definition":
		addUnique(&profile.DeploymentArtifacts, "AWS Containers")
		addUniqueMetadata(profile, "terraform.aws.platform_services", classifyContainerPlatform(resourceType))
		profile.AddEvidence("platform", filePath, resourceType)
	case resourceType == "aws_lambda_function":
		addUnique(&profile.RuntimeArtifacts, "AWS Lambda")
		addUniqueMetadata(profile, "terraform.aws.compute_services", "Lambda")
		profile.AddEvidence("runtime", filePath, "AWS Lambda")
	case resourceType == "aws_api_gateway_rest_api" || resourceType == "aws_apigatewayv2_api":
		addUnique(&profile.Integrations, "Amazon API Gateway")
		addUniqueMetadata(profile, "terraform.aws.integration_services", "API Gateway")
		profile.AddEvidence("integration", filePath, "Amazon API Gateway")
	case resourceType == "aws_stepfunctions_state_machine" || resourceType == "aws_sfn_state_machine":
		addUniqueMetadata(profile, "terraform.aws.orchestration_services", "Step Functions")
		profile.AddEvidence("orchestration", filePath, "Step Functions")
		profile.AddPattern("Saga", "medium", "Step Functions em Terraform sugere orquestracao de processos distribuidos.")
	case resourceType == "aws_kinesis_stream" || resourceType == "aws_kinesis_firehose_delivery_stream":
		addUnique(&profile.Messaging, "Kinesis")
		addUniqueMetadata(profile, "terraform.aws.messaging_services", "Kinesis")
		profile.AddEvidence("messaging", filePath, "Kinesis")
	case resourceType == "aws_s3_bucket":
		addUniqueMetadata(profile, "terraform.aws.storage_services", "S3")
		profile.AddEvidence("storage", filePath, "S3")
	case resourceType == "aws_secretsmanager_secret" || resourceType == "aws_ssm_parameter":
		addUniqueMetadata(profile, "terraform.aws.config_services", "Secrets and Parameters")
		profile.AddEvidence("config", filePath, resourceType)
	case resourceType == "aws_lb" || resourceType == "aws_alb" || resourceType == "aws_lb_target_group" || resourceType == "aws_lb_listener":
		addUniqueMetadata(profile, "terraform.aws.network_services", "Load Balancer")
		profile.AddEvidence("network", filePath, resourceType)
	case resourceType == "aws_vpc" || resourceType == "aws_subnet" || resourceType == "aws_security_group":
		addUniqueMetadata(profile, "terraform.aws.network_services", "VPC")
		profile.AddEvidence("network", filePath, resourceType)
	default:
		if strings.HasPrefix(resourceType, "aws_") {
			addUniqueMetadata(profile, "terraform.aws.other_resources", resourceType)
		}
	}
}

func classifyContainerPlatform(resourceType string) string {
	switch {
	case strings.HasPrefix(resourceType, "aws_eks_"):
		return "EKS"
	case strings.HasPrefix(resourceType, "aws_ecs_"):
		return "ECS"
	default:
		return "Containers"
	}
}

func (d InfraDetector) inspectResources(filePath string, profile *ApplicationProfile, content []byte) {
	if content == nil {
		read, err := os.ReadFile(filePath)
		if err != nil {
			return
		}
		content = read
	}

	text := string(content)
	patterns := []struct {
		regex  *regexp.Regexp
		target *[]string
		name   string
	}{
		{regexp.MustCompile(`(?i)cpu:\s*['"]?([0-9.]+m?)`), &profile.Resources.CPULimits, "cpu_limits"},
		{regexp.MustCompile(`(?i)memory:\s*['"]?([0-9A-Za-z.]+)`), &profile.Resources.MemoryLimits, "memory_limits"},
		{regexp.MustCompile(`(?is)requests:\s*[\s\S]{0,80}?cpu:\s*['"]?([0-9.]+m?)`), &profile.Resources.CPURequests, "cpu_requests"},
		{regexp.MustCompile(`(?is)requests:\s*[\s\S]{0,120}?memory:\s*['"]?([0-9A-Za-z.]+)`), &profile.Resources.MemoryRequests, "memory_requests"},
	}

	for _, pattern := range patterns {
		for _, match := range pattern.regex.FindAllStringSubmatch(text, -1) {
			if len(match) < 2 {
				continue
			}
			value := match[1]
			exists := false
			for _, current := range *pattern.target {
				if current == value {
					exists = true
					break
				}
			}
			if exists {
				continue
			}
			*pattern.target = append(*pattern.target, value)
			profile.AddEvidence("resource", filePath, pattern.name+"="+value)
		}
	}
}
