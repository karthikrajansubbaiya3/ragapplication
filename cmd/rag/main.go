package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"ragapp/app"
	"ragapp/config"
	"syscall"
	//	"honnef.co/go/tools/config"
	//"honnef.co/go/tools/config"
)

func main() {
	//we nee to setup
	//-app
	//-config
	//-llm client
	//read-eval-print loop (REPL)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	//syscall.sigterm cleans everything when we enter ctrl+c or app gets sigterm
	defer stop()
	if err := app.Run(ctx, config.Load()); err != nil {
		fmt.Println(os.Stderr, err)
		os.Exit(1)
		//exit non zero calling means something went wrong in the app

	}

}
