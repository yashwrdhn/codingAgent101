package main

import (
	"fmt"
	"os"
	"context"

	

	"harness/internal/cli"
	"harness/internal/llm"
	"harness/internal/conversations"
)

type Config struct {
	Model string 
	APIKey string
}

func main(){
	fmt.Println("bello")

	cfg, err := LoadConfig()
	if err != nil{
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(cfg.Model)
	ctx := context.Background()

	client, err := getLLMClient(ctx, cfg) 
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}


	var provider llm.Provider = llm.NewGeminiProvider(client, cfg.Model)
	repo := conversation.NewInMemoryRepository()
	mgr := conversation.NewManager(repo)

	if len(os.Args) == 1{
		handler := cli.Loop{Provider: provider, Manager: mgr}
		if err := handler.Run(ctx); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	} 
}


func run(args []string) error {
	if len(args) == 0 {
		fmt.Println("ok, handle trust your directory here. -c continue session flag is not planned yet, so its fine.")
		// TO DO
		return nil
	}
	switch args[0] {
	case "version":
		fmt.Println("v0.0.1")
		return nil

	case "continue":
		fmt.Println("this looks for ./harness-data folder and check for older sessions")
		// TO DO
		return nil
	default:
		fmt.Println(args)
		return nil
	}
}


func LoadConfig() (Config, error) {
	return Config{
		Model: envOrDefault("LLM", "gemini-2.5-flash"),
		APIKey: envOrDefault("LLM_KEY", ""),
	}, nil

}

func envOrDefault(key string, fallback string) (string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}