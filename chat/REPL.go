package chat

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"ragapp/llm"
	"strings"
	"sync"
	"time"
)

//options is actually what we will use to configure a single repl session a single chat session

type Options struct {
	SystemPromptFile string
}

//systemmarkdown file its a path to text or markdown file whose contents become the begning of the conversation session
//in other words set some rule
// we might tell llm you can only answer this kind of question, or you must answer
// in a particular language
// whatever the case may be
//and it take the context
// and it takes client pointer as llm
//and options
//stdin we are reading from keyboard
//llm is that every request you make is stateless

func RunRepl(ctx context.Context, client *llm.Client, opts Options) error {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	history, err := seedHistory(opts.SystemPromptFile)
	if err != nil {
		return err
	}
	fmt.Println("chat session started.Type q to quit ")

	for {
		fmt.Println("\n> ")
		if !in.Scan() {
			if err := in.Err(); err != nil {
				return err
			}
			return nil
		}
		input := strings.TrimSpace(in.Text())
		if input == "" {
			continue
		}
		if strings.EqualFold(input, "q") || strings.EqualFold(input, "/exit") || strings.EqualFold(input, "exit") || strings.EqualFold(input, "quit") {
			fmt.Println("good bye")
			return nil
		}
		history = append(history, llm.Message{Role: "User", Content: input})
		spin := startSpinner("thinking")
		var stopOnce sync.Once
		reply, err := client.ChatStream(ctx, history, func(s string) {
			stopOnce.Do(spin.Stop)
			fmt.Print(s)

		})
	}

}

type spinner struct {
	stop chan struct{}
	done chan struct{}
	once sync.Once
}

func startSpinner(label string) *spinner {
	s := &spinner{stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(s.done)
		//frames for spinner
		frames := []string{"|", "/", "-", "\\"}
		t := time.NewTicker(80 * time.Millisecond)
		defer t.Stop()
		i := 0
		for {
			select {
			case <-stop:
				fmt.Println("\r\033[K]")
				return
			case <-t.C:
				fmt.Printf("\r%s %s", frames[i%len(frames)], label)
				i++
			}
		}
	}()
	return s

}

func (s *spinner) Stop() {
	s.once.Do(func() { close(s.stop) })
	<-s.done
}

// it just takes path,which is a string and that path is to the system prompt file
func seedHistory(path string) ([]llm.Message, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil

	}
	if err != nil {
		return nil, fmt.Errorf("read system prompt: %w", err)
	}
	content := strings.TrimSpace(string(data))
	if content == "" {
		return nil, nil
	}
	return []llm.Message{{
		Role:    "system",
		Content: content}}, nil
}
