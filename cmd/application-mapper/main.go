package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"application-mapper/internal/mapper"
)

func main() {
	output := flag.String("output", "", "Arquivo JSON opcional para salvar o resultado.")
	portfolio := flag.Bool("portfolio", false, "Analisa um diretorio com varios repositorios/aplicacoes e consolida dependencias entre eles.")
	mermaidOutput := flag.String("mermaid-output", "", "Arquivo opcional para exportar o grafo Mermaid do modo portfolio.")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "uso: application-mapper [--portfolio] [--output arquivo.json] <caminho>")
		os.Exit(2)
	}

	targetPath, err := filepath.Abs(flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao resolver caminho: %v\n", err)
		os.Exit(1)
	}

	info, err := os.Stat(targetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "caminho informado nao existe: %s\n", targetPath)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "o caminho precisa ser um diretorio: %s\n", targetPath)
		os.Exit(1)
	}

	var payload any
	if *portfolio {
		scanner := mapper.NewPortfolioScanner()
		payload = scanner.Scan(targetPath)
	} else {
		scanner := mapper.NewApplicationScanner()
		payload = scanner.Scan(targetPath)
	}

	outputBytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao serializar resultado: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(outputBytes))

	if *output != "" {
		if err := os.WriteFile(*output, append(outputBytes, '\n'), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "erro ao salvar arquivo de saida: %v\n", err)
			os.Exit(1)
		}
	}

	if *mermaidOutput != "" {
		report, ok := payload.(mapper.PortfolioReport)
		if !ok {
			fmt.Fprintln(os.Stderr, "mermaid-output so pode ser usado com --portfolio")
			os.Exit(1)
		}
		if err := os.WriteFile(*mermaidOutput, []byte(mapper.RenderPortfolioMermaid(report)), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "erro ao salvar arquivo Mermaid: %v\n", err)
			os.Exit(1)
		}
	}
}
