# Application Mapper

Ferramenta em Go para mapear aplicacoes e gerar um inventario arquitetural inicial a partir do codigo-fonte.

O objetivo deste MVP e identificar, de forma automatizada:

- linguagem e stack tecnologica
- frameworks e artefatos de build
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

Saida padrao:

- resumo em JSON no terminal
- arquivo opcional com o relatorio consolidado
- modo portfolio com aplicacoes + relacoes inferidas
- export opcional em Mermaid para visualizacao do mapa

## Estrategia

O scanner trabalha por detectores independentes. Cada detector coleta evidencias no repositorio e produz inferencias pequenas e rastreaveis.

Isso permite evoluir a cobertura por linguagem e por framework sem acoplar tudo em uma unica regra:

- `ManifestDetector`: descobre linguagem, build e dependencias principais
- `ConfigDetector`: encontra banco, mensageria, integracoes e cloud
- `InfraDetector`: analisa `Dockerfile`, `docker-compose`, `k8s`, `Terraform` e `CloudFormation`
- `PatternDetector`: aplica heuristicas para `CQRS`, `Saga`, eventos e microservicos

Hoje o `InfraDetector` tambem extrai detalhes estruturados:

- `docker-compose`: servicos, imagens, portas e runtimes como Redis/Kafka/RabbitMQ
- `Helm`: chart, versao, repositorio de imagem, tag e sinais como ingress/autoscaling
- `Terraform`: providers, modules, resources, sources e alguns mapeamentos AWS para banco/mensageria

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
