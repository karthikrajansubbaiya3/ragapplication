package app

import (
	"context"
	"ragapp/config"
	"ragapp/llm"
)

func Run(ctx context.Context, config config.Config) error {
	client := llm.New(config) //this is the one thats going to gives our client to connect to our large language model
	// //what is chat options well we are going to give it a system prompt file and thats nothing more than a series of instruction invisible to user that are given to llm at the begning of any chat
	return chat.RunREPL(ctx, client, chat.Options{
		systemPromptFile: config.SystemPromptFile,
	})

}
