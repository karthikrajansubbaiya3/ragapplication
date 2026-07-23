package llm

import (
	"context"
	"ragapp/config"
	"strings"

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
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	if cfg.APIKey != "" {
		opts = append(opts, option.WithAPIKey(cfg.APIKey))
	}
	return &Client{cfg: cfg, sdk: openai.NewClient(opts...)}
}

// ondelta -onchange in other words
func (c *Client) ChatStream(ctx context.Context, messages []Message, onDelta func(string)) (Message, error) {
	stream := c.sdk.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
		Model:    c.cfg.Model,
		Messages: toSDKMessages(messages),
	})
	defer stream.Close() //when this function exists close the stream otherwise we have leak and bad things will happen
	var content strings.Builder
	role := "assistant"
	//if anything in forloop executes

	for stream.Next() {
		chunk := stream.Current()
		if len(chunk.Choices) == 0 {
			continue
		}
		delta := chunk.Choices[0].Delta
		// choices at index zero .delta holds just the new bit of information since the previous chunk not the cumulative content,not the entire response
		if delta.Role != "" {
			role = delta.Role
		}
		if delta.Content != "" {
			content.WriteString(delta.Content)
			//it takes this fragment and its appends it to the cumlative response because we need to keep track of response is to maintain conversation state

			if onDelta != nil {
				onDelta(delta.Content)
			}
			//streaming hook rather than waiting for whole response as it arrives each fragment

		}

		if err := stream.Err(); err != nil {
			return Message{}, err
		}

	}
	return Message{Role: role, Content: content.String()}, nil
}

func toSDKMessages(Messages []Message) []openai.ChatCompletionMessageParamUnion {
	out := make([]openai.ChatCompletionMessageParamUnion, 0, len(Messages))
	for _, m := range Messages {
		switch m.Role {
		case "system":

			out = append(out, openai.SystemMessage(m.Content))

		case "assistant":
			out = append(out, openai.AssistantMessage(m.Content))

		default:
			out = append(out, openai.UserMessage(m.Content))
		}
	}
	return out
}
