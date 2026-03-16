package mapper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplicationScannerDetectsCoreSignals(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "go.mod"), "module orders\n\ngo 1.25.0\n")
	writeFile(t, filepath.Join(root, "cmd", "main.go"), "package main\n\nfunc main() {}\n")
	writeFile(t, filepath.Join(root, "internal", "application", "command_handler.go"), "package application\n\ntype CreateOrderCommand struct{}\ntype CreateOrderCommandHandler struct{}\ntype GetOrderQuery struct{}\ntype GetOrderQueryHandler struct{}\n")
	writeFile(t, filepath.Join(root, "application.yaml"), "spring.datasource.url=jdbc:postgresql://localhost:5432/orders\nmessaging.kafka.bootstrap-servers=localhost:9092\n")
	writeFile(t, filepath.Join(root, "k8s", "deployment.yaml"), "kind: Deployment\nspec:\n  template:\n    spec:\n      containers:\n        - name: orders\n          resources:\n            requests:\n              cpu: 250m\n              memory: 256Mi\n            limits:\n              cpu: 500m\n              memory: 512Mi\n")

	scanner := NewApplicationScanner()
	profile := scanner.Scan(root)

	assertContains(t, profile.Languages, "Go")
	assertContains(t, profile.BuildTools, "Go Modules")
	assertContains(t, profile.Databases, "PostgreSQL")
	assertContains(t, profile.Messaging, "Kafka")
	assertContains(t, profile.DeploymentArtifacts, "Kubernetes")
	assertContainsPattern(t, profile.Patterns, "CQRS")
	assertContainsPattern(t, profile.Patterns, "Event-Driven")
	assertContainsPattern(t, profile.Patterns, "Microservices")
	assertContains(t, profile.Resources.CPURequests, "250m")
	assertContains(t, profile.Resources.MemoryLimits, "512Mi")
}

func TestManifestAndPropertyFilesAreUsedInAnalysis(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "pom.xml"), `
<project>
  <dependencies>
    <dependency>
      <groupId>org.springframework.boot</groupId>
      <artifactId>spring-boot-starter-web</artifactId>
    </dependency>
    <dependency>
      <groupId>org.springframework.kafka</groupId>
      <artifactId>spring-kafka</artifactId>
    </dependency>
    <dependency>
      <groupId>org.postgresql</groupId>
      <artifactId>postgresql</artifactId>
    </dependency>
  </dependencies>
</project>
`)
	writeFile(t, filepath.Join(root, "application.properties"), `
spring.application.name=orders-service
server.port=8081
spring.datasource.url=jdbc:postgresql://localhost:5432/orders
spring.kafka.bootstrap-servers=broker:9092
payments.base-url=https://payments.internal
spring.profiles.active=prod
`)

	scanner := NewApplicationScanner()
	profile := scanner.Scan(root)

	assertContains(t, profile.BuildTools, "Maven")
	assertContains(t, profile.Frameworks, "Spring Boot")
	assertContains(t, profile.Databases, "PostgreSQL")
	assertContains(t, profile.Messaging, "Kafka")
	assertContains(t, profile.Metadata["manifest.maven.dependencies"], "org.springframework.boot:spring-boot-starter-web")
	assertContains(t, profile.Metadata["config.application_names"], "orders-service")
	assertContains(t, profile.Metadata["config.ports"], "8081")
	assertContains(t, profile.Metadata["config.datasources"], "jdbc:postgresql://localhost:5432/orders")
	assertContains(t, profile.Metadata["config.messaging_destinations"], "broker:9092")
	assertContains(t, profile.Metadata["config.endpoints"], "https://payments.internal")
	assertContains(t, profile.Metadata["config.profiles"], "prod")
}

func TestPatternDetectorSkipsRuleFiles(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "internal", "rules", "pattern_detector.go"), "package rules\n\nvar patternIndicators = map[string]string{\"Saga\":\"saga\"}\n")
	writeFile(t, filepath.Join(root, "cmd", "main.go"), "package main\n\nfunc main() {}\n")

	profile := NewApplicationProfile("demo", root)
	PatternDetector{}.Detect(root, &profile)

	for _, pattern := range profile.Patterns {
		if pattern.Name == "Saga" || pattern.Name == "CQRS" || pattern.Name == "Event-Driven" {
			t.Fatalf("pattern %s should not have been detected from rule files", pattern.Name)
		}
	}
}

func TestRenderPortfolioMermaid(t *testing.T) {
	report := PortfolioReport{
		RootPath: "/tmp/portfolio",
		Applications: []ApplicationProfile{
			NewApplicationProfile("orders", "/tmp/portfolio/orders"),
			NewApplicationProfile("payments", "/tmp/portfolio/payments"),
		},
		Edges: []ApplicationEdge{
			{Source: "orders", Target: "payments", Relation: "integration", Evidence: "http://payments"},
		},
	}

	graph := RenderPortfolioMermaid(report)

	if !strings.Contains(graph, `orders["orders"]`) {
		t.Fatalf("expected orders node in graph, got %s", graph)
	}
	if !strings.Contains(graph, `orders -->|integration| payments`) {
		t.Fatalf("expected integration edge in graph, got %s", graph)
	}
}

func TestBuildArchitectureGraph(t *testing.T) {
	report := PortfolioReport{
		RootPath: "/tmp/portfolio",
		Applications: []ApplicationProfile{
			{
				ApplicationName:     "orders",
				RootPath:            "/tmp/portfolio/orders",
				Languages:           []string{"Go"},
				Frameworks:          []string{"Gin"},
				Databases:           []string{"PostgreSQL"},
				Messaging:           []string{"Kafka"},
				CloudProviders:      []string{"AWS"},
				DeploymentArtifacts: []string{"Kubernetes"},
				Patterns:            []DetectedPattern{{Name: "CQRS", Confidence: "high"}},
				Metadata:            map[string][]string{},
			},
			{
				ApplicationName: "payments",
				RootPath:        "/tmp/portfolio/payments",
				Languages:       []string{"Java"},
				Metadata:        map[string][]string{},
			},
		},
		Edges: []ApplicationEdge{
			{Source: "orders", Target: "payments", Relation: "integration", Evidence: "http://payments"},
		},
	}

	graph := BuildArchitectureGraph(report)

	assertGraphNode(t, graph.Nodes, "application:orders", "Application")
	assertGraphNode(t, graph.Nodes, "database:postgresql", "Database")
	assertGraphEdge(t, graph.Edges, "application:orders", "application:payments", "INTEGRATION")
	assertGraphEdge(t, graph.Edges, "application:orders", "pattern:cqrs", "IMPLEMENTS_PATTERN")
}

func TestRenderArchitectureGraphCypher(t *testing.T) {
	graph := ArchitectureGraph{
		Nodes: []GraphNode{
			{ID: "application:orders", Label: "orders", Type: "Application"},
			{ID: "database:postgresql", Label: "PostgreSQL", Type: "Database"},
		},
		Edges: []GraphEdge{
			{Source: "application:orders", Target: "database:postgresql", Type: "USES_DATABASE"},
		},
	}

	cypher := RenderArchitectureGraphCypher(graph)

	if !strings.Contains(cypher, "MERGE (n:APPLICATION") {
		t.Fatalf("expected application node merge in cypher, got %s", cypher)
	}
	if !strings.Contains(cypher, "MERGE (a)-[:USES_DATABASE]->(b);") {
		t.Fatalf("expected database edge in cypher, got %s", cypher)
	}
}

func TestInfraDetectorExtractsDockerComposeHelmAndTerraform(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "docker-compose.yml"), "services:\n  api:\n    image: company/orders-api:1.0.0\n    ports:\n      - \"8080:8080\"\n  redis:\n    image: redis:7\n")
	writeFile(t, filepath.Join(root, "helm", "Chart.yaml"), "apiVersion: v2\nname: orders\nversion: 0.1.0\n")
	writeFile(t, filepath.Join(root, "helm", "values.yaml"), "image:\n  repository: company/orders-api\n  tag: 1.0.0\ningress:\n  enabled: true\nautoscaling:\n  enabled: true\n")
	writeFile(t, filepath.Join(root, "infra", "main.tf"), "provider \"aws\" {}\nmodule \"network\" { source = \"terraform-aws-modules/vpc/aws\" }\nresource \"aws_sqs_queue\" \"orders\" {}\nresource \"aws_dynamodb_table\" \"orders\" {}\n")

	profile := NewApplicationProfile("orders", root)
	InfraDetector{}.Detect(root, &profile)

	assertContains(t, profile.DeploymentArtifacts, "Docker Compose")
	assertContains(t, profile.DeploymentArtifacts, "Helm")
	assertContains(t, profile.DeploymentArtifacts, "Terraform")
	assertContains(t, profile.CloudProviders, "AWS")
	assertContains(t, profile.Databases, "Redis")
	assertContains(t, profile.Databases, "DynamoDB")
	assertContains(t, profile.Messaging, "Amazon SQS")
	assertContains(t, profile.Metadata["docker_compose.services"], "api")
	assertContains(t, profile.Metadata["docker_compose.images"], "company/orders-api:1.0.0")
	assertContains(t, profile.Metadata["helm.charts"], "orders")
	assertContains(t, profile.Metadata["helm.features"], "ingress")
	assertContains(t, profile.Metadata["terraform.providers"], "aws")
	assertContains(t, profile.Metadata["terraform.modules"], "network")
	assertContains(t, profile.Metadata["terraform.resources"], "aws_sqs_queue")
}

func TestInfraDetectorClassifiesAWSPlatformsFromTerraform(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "infra", "main.tf"), `
provider "aws" {}
resource "aws_rds_cluster" "orders" {}
resource "aws_elasticache_replication_group" "cache" {}
resource "aws_msk_cluster" "stream" {}
resource "aws_lambda_function" "worker" {}
resource "aws_eks_cluster" "platform" {}
resource "aws_apigatewayv2_api" "public" {}
resource "aws_stepfunctions_state_machine" "orchestrator" {}
resource "aws_s3_bucket" "artifacts" {}
resource "aws_security_group" "app" {}
`)

	profile := NewApplicationProfile("orders", root)
	InfraDetector{}.Detect(root, &profile)

	assertContains(t, profile.Databases, "RDS")
	assertContains(t, profile.Databases, "Redis")
	assertContains(t, profile.Messaging, "Kafka")
	assertContains(t, profile.RuntimeArtifacts, "AWS Lambda")
	assertContains(t, profile.DeploymentArtifacts, "AWS Containers")
	assertContains(t, profile.Integrations, "Amazon API Gateway")
	assertContains(t, profile.Metadata["terraform.aws.database_services"], "RDS")
	assertContains(t, profile.Metadata["terraform.aws.database_services"], "ElastiCache")
	assertContains(t, profile.Metadata["terraform.aws.messaging_services"], "MSK")
	assertContains(t, profile.Metadata["terraform.aws.compute_services"], "Lambda")
	assertContains(t, profile.Metadata["terraform.aws.platform_services"], "EKS")
	assertContains(t, profile.Metadata["terraform.aws.integration_services"], "API Gateway")
	assertContains(t, profile.Metadata["terraform.aws.orchestration_services"], "Step Functions")
	assertContains(t, profile.Metadata["terraform.aws.storage_services"], "S3")
	assertContains(t, profile.Metadata["terraform.aws.network_services"], "VPC")
	assertContainsPattern(t, profile.Patterns, "Saga")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
}

func assertContains(t *testing.T, items []string, expected string) {
	t.Helper()
	for _, item := range items {
		if item == expected {
			return
		}
	}
	t.Fatalf("expected %q in %v", expected, items)
}

func assertContainsPattern(t *testing.T, items []DetectedPattern, expected string) {
	t.Helper()
	for _, item := range items {
		if item.Name == expected {
			return
		}
	}
	t.Fatalf("expected pattern %q in %v", expected, items)
}

func assertGraphNode(t *testing.T, nodes []GraphNode, id, nodeType string) {
	t.Helper()
	for _, node := range nodes {
		if node.ID == id && node.Type == nodeType {
			return
		}
	}
	t.Fatalf("expected node %q of type %q in %v", id, nodeType, nodes)
}

func assertGraphEdge(t *testing.T, edges []GraphEdge, source, target, edgeType string) {
	t.Helper()
	for _, edge := range edges {
		if edge.Source == source && edge.Target == target && edge.Type == edgeType {
			return
		}
	}
	t.Fatalf("expected edge %s -[%s]-> %s in %v", source, edgeType, target, edges)
}
