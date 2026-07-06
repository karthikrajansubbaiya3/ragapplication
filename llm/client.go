package llm

import (
	"ragapp/config"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type Message struct {
	Role    string `json:"role"`    //role is typically system user or assistantit its one of three others
	Content string `json:"content"` //payload of message
}
type Client struct {
	cfg config.Config
	sdk openai.Client
}

func New(cfg config.Config) *Client {
	opts := []option.RequestOption{}
	if cfg.BaseURL!=""{
		opts=append(opts,option.WithBaseURL(cfg.BaseURL) )
	}
	if cfg.APIKey!=""{
		opts=append(opts,option.WithAPIKey(cfg.APIKey) )
	}
	return &Client{cfg: cfg, sdk: openai.NewClient(opts...)}
}
