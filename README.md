# Application Mapper

Ferramenta em Go para mapear aplicacoes e gerar um inventario arquitetural inicial a partir do codigo-fonte.

O objetivo deste MVP e identificar, de forma automatizada:

- linguagem e stack tecnologica
- frameworks e artefatos de build
- dependencias declaradas em manifests das principais linguagens
- bancos de dados e mensageria
- configuracoes de CPU e memoria
- indicios de integracoes entre aplicacoes
- indicios de padroes arquiteturais como `CQRS` e `Saga`
- sinais de uso de AWS e outros artefatos de infraestrutura

## Como usar

```bash
go run ./cmd/application-mapper --output report.json /caminho/do/repositorio
```

Para analisar uma pasta com varios repositórios:

```bash
go run ./cmd/application-mapper --portfolio --output portfolio.json /caminho/do/portfolio
```

Para exportar um grafo Mermaid do portfolio:

```bash
go run ./cmd/application-mapper --portfolio --output portfolio.json --mermaid-output portfolio.mmd /caminho/do/portfolio
```

Para persistir o grafo estrutural para consultas:

```bash
go run ./cmd/application-mapper --portfolio --graph-output architecture-graph.json --graph-cypher-output architecture-graph.cypher /caminho/do/portfolio
```

Saida padrao:

- resumo em JSON no terminal
- arquivo opcional com o relatorio consolidado
- modo portfolio com aplicacoes + relacoes inferidas
- export opcional em Mermaid para visualizacao do mapa
- export opcional do grafo estrutural em JSON e Cypher

## Estrategia

O scanner trabalha por detectores independentes. Cada detector coleta evidencias no repositorio e produz inferencias pequenas e rastreaveis.

Isso permite evoluir a cobertura por linguagem e por framework sem acoplar tudo em uma unica regra:

- `ManifestDetector`: descobre linguagem, build e dependencias principais
- `ConfigDetector`: encontra banco, mensageria, integracoes, cloud e extrai chaves estruturadas de arquivos de propriedades/configuracao
- `InfraDetector`: analisa `Dockerfile`, `docker-compose`, `k8s`, `Terraform` e `CloudFormation`
- `PatternDetector`: aplica heuristicas para `CQRS`, `Saga`, eventos e microservicos

Hoje o scanner faz leitura mais estruturada de arquivos de dependencias como:

- `pom.xml`
- `build.gradle` e `build.gradle.kts`
- `package.json`
- `requirements.txt`
- `pyproject.toml`
- `go.mod`
- `Cargo.toml`
- `Gemfile`
- `composer.json`
- `*.csproj`

E tambem aproveita arquivos de propriedades/configuracao como:

- `application.properties`
- `application.yml` e `application.yaml`
- `bootstrap.properties`
- `.env`
- `.conf`, `.ini`, `.json`, `.xml`

Esses arquivos alimentam metadados como:

- `manifest.maven.dependencies`
- `manifest.npm.dependencies`
- `manifest.go.dependencies`
- `config.application_names`
- `config.ports`
- `config.datasources`
- `config.messaging_destinations`
- `config.endpoints`
- `config.profiles`

Hoje o `InfraDetector` tambem extrai detalhes estruturados:

- `docker-compose`: servicos, imagens, portas e runtimes como Redis/Kafka/RabbitMQ
- `Helm`: chart, versao, repositorio de imagem, tag e sinais como ingress/autoscaling
- `Terraform`: providers, modules, resources, sources e alguns mapeamentos AWS para banco/mensageria

## Estrutura do codigo

Os principais arquivos Go do projeto estao organizados para separar CLI, modelo, orquestracao e detectores:

- `cmd/application-mapper/main.go`: ponto de entrada do CLI. Le flags como `--portfolio`, `--output` e `--mermaid-output`, executa o scanner e escreve a saida JSON.
- `internal/mapper/models.go`: define as estruturas principais do dominio, como `ApplicationProfile`, `PortfolioReport`, `Evidence`, `DetectedPattern` e `ResourceProfile`.
- `internal/mapper/scanner.go`: orquestra a execucao dos detectores. O `ApplicationScanner` analisa um repositorio e o `PortfolioScanner` consolida varias aplicacoes e tenta inferir relacoes entre elas.
- `internal/mapper/detector.go`: define a interface comum dos detectores.
- `internal/mapper/fs.go`: contem o utilitario de varredura de arquivos, ignorando pastas como `.git`, `node_modules`, `build` e `target`.
- `internal/mapper/manifest_detector.go`: detecta linguagem, ferramenta de build e dependencias principais a partir de arquivos como `go.mod`, `pom.xml`, `package.json` e similares.
- `internal/mapper/config_detector.go`: procura sinais de bancos, mensageria, cloud e integracoes em arquivos de configuracao.
- `internal/mapper/infra_detector.go`: analisa artefatos de infraestrutura como `Dockerfile`, `docker-compose`, Kubernetes, Helm e Terraform, incluindo CPU, memoria e servicos AWS.
- `internal/mapper/pattern_detector.go`: aplica heuristicas para inferir padroes arquiteturais como `CQRS`, `Saga`, `Event-Driven` e `Microservices`.
- `internal/mapper/graph.go`: gera uma visao em Mermaid a partir do `PortfolioReport`.
- `internal/mapper/graph.go`: gera Mermaid, constroi o grafo estrutural de arquitetura e exporta esse grafo em JSON ou Cypher.
- `internal/mapper/scanner_test.go`: contem testes de regressao com estruturas temporarias para validar a deteccao de stack, infraestrutura, padroes e grafo.

## Persistencia em grafo

O projeto agora consegue persistir o resultado do portfolio como um grafo estruturado, pronto para consulta:

- `graph-output`: salva um JSON com `nodes` e `edges`
- `graph-cypher-output`: gera comandos `MERGE` em Cypher para carga em Neo4j

O grafo inclui, por exemplo:

- nos de `Application`, `Language`, `Framework`, `Database`, `Messaging`, `CloudProvider`, `Pattern`
- relacoes como `USES_DATABASE`, `USES_MESSAGING`, `HOSTED_ON`, `IMPLEMENTS_PATTERN` e `INTEGRATION`

Isso permite consultas como:

- quais aplicacoes usam `Kafka`
- quais servicos implementam `CQRS`
- quais aplicacoes dependem de outra aplicacao do portfolio
- quais servicos estao em `AWS` e usam `PostgreSQL`

## Proximos passos recomendados

1. Adicionar parse semantico por linguagem usando plugins dedicados.
2. Conectar com repositorios Git e pipelines CI/CD para escanear em lote.
3. Persistir resultados em um grafo para consultas de dependencia entre aplicacoes.
4. Incorporar LLM apenas na etapa de classificacao/enriquecimento, mantendo a coleta baseada em evidencias.

## Exemplo de uso arquitetural

Voce pode apontar o scanner para centenas de repositorios e consolidar os resultados em uma base unica. A partir disso, fica viavel responder perguntas como:

- quais servicos dependem de Kafka e PostgreSQL
- quais aplicacoes expostas na AWS ainda nao definem requests/limits
- onde ha sinais de `CQRS` ou `Saga`
- quais stacks estao em uso por dominio ou tribo
- quais aplicacoes parecem integrar com outras aplicacoes internas do portfolio
