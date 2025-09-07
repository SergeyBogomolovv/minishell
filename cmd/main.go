package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"

	"github.com/SergeyBogomolovv/minishell"
)

func main() {
	var running atomic.Bool

	// Обрабатываем Ctrl+C
	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt)
	defer signal.Stop(sigch)

	go func() {
		for range sigch {
			if !running.Load() {
				fmt.Fprintln(os.Stdout)
				fmt.Fprintln(os.Stdout, "minishell>")
			}
		}
	}()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Fprint(os.Stdout, "minishell> ")

		line, err := reader.ReadString('\n')
		// Получили Ctrl+D
		if errors.Is(err, io.EOF) {
			return
		}
		// Неизвестная ошибка
		if err != nil {
			fmt.Fprintln(os.Stderr, "read error:", err)
			continue
		}

		// Подставляем переменные окружения и убираем лишние пробелы
		line = os.ExpandEnv(strings.TrimSpace(line))
		// Выход из программы
		if line == "exit" {
			return
		}
		if line == "" {
			continue
		}

		pipeline := minishell.ExtractPipeline(line)
		running.Store(true)
		minishell.RunPipeline(pipeline, os.Stdin, os.Stdout, os.Stderr)
		running.Store(false)
	}
}
