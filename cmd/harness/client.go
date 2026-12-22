package main

import (
	"context"
	"fmt"
	
	"google.golang.org/genai"
)

func getLLMClient(ctx context.Context, cfg Config) (*genai.Client, error){
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: cfg.APIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("create genai cleint: %w", err)		
	}
	return client, nil
}