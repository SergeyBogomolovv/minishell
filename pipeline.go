package minishell

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
)

func splitPipes(s string) []string {
	parts := strings.Split(s, "|")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ExtractPipeline преобразует строку в пайплайн команд
func ExtractPipeline(line string) []Command {
	parts := splitPipes(line)
	pipeline := make([]Command, 0, len(parts))
	for _, p := range parts {
		args := strings.Fields(p)
		if len(args) == 0 {
			continue
		}
		pipeline = append(pipeline, NewCommand(args[0], args[1:]))
	}
	return pipeline
}

// RunPipeline выполняет пайплайн команд
func RunPipeline(commands []Command, stdin io.Reader, stdout, stderr io.Writer) {
	// Если в пайплане нет команд, то ничего не делаем
	if len(commands) == 0 {
		return
	}

	// Если в пайплане только одна команда, то выполняем ее
	if len(commands) == 1 {
		commands[0].SetIO(stdin, stdout, stderr)
		if commands[0].IsBuiltin() {
			commands[0].RunBuiltin()
		} else {
			if err := commands[0].External().Run(); err != nil {
				fmt.Fprintln(stderr, err)
			}
		}
		return
	}

	// Запрещаем cd в пайплане
	for _, command := range commands {
		if command.Name() == "cd" {
			fmt.Fprintln(stderr, "cd: not allowed in pipeline")
			return
		}
	}

	var leaderPID atomic.Int64

	// Сигнал о том что пайплайн завершился
	done := make(chan struct{})
	defer close(done)

	// Канал для перехвата SIGINT во время выполнения пайплайна
	sigch := make(chan os.Signal, 1)
	signal.Notify(sigch, os.Interrupt)
	defer signal.Stop(sigch)

	go func() {
		for {
			select {
			case <-done:
				return
			case <-sigch:
				pid := int(leaderPID.Load())
				if pid != 0 {
					// Отправим SIGINT всей процесс-группе пайплайна
					syscall.Kill(-pid, syscall.SIGINT)
				}
			}
		}
	}()

	var (
		wg   sync.WaitGroup
		prev io.ReadCloser
	)

	for i, command := range commands {
		var (
			in  io.ReadCloser
			out io.WriteCloser
		)
		cleanup := func() {
			if in != nil {
				in.Close()
			}
			if out != nil {
				out.Close()
			}
		}

		if prev != nil {
			in = prev
		}

		// Для всех, кроме последнего, создаём промежуточный pipe
		if i < len(commands)-1 {
			rp, wp, err := os.Pipe()
			if err != nil {
				fmt.Fprintln(stderr, err)
				return
			}
			out = wp
			prev = rp
		} else {
			prev = nil
		}

		// Указываем IO для комманды
		if in != nil {
			command.Stdin = in
		} else {
			command.Stdin = stdin
		}
		if out != nil {
			command.Stdout = out
		} else {
			command.Stdout = stdout
		}
		command.Stderr = stderr

		// запускаем комманду
		if command.IsBuiltin() {
			wg.Go(func() {
				// встроенные работают не в группе
				command.RunBuiltin()
				cleanup()
			})
		} else {
			cmd := command.External()

			// Объединяем все процессы пайплайна в одну группу
			pid := int(leaderPID.Load())
			if pid == 0 {
				cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			} else {
				cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: pid}
			}

			wg.Go(func() {
				if err := cmd.Start(); err != nil {
					fmt.Fprintln(stderr, err)
				}
				if cmd.Process != nil {
					leaderPID.CompareAndSwap(0, int64(cmd.Process.Pid))
				}
				if err := cmd.Wait(); err != nil {
					fmt.Fprintln(stderr, err)
				}
				cleanup()
			})
		}
	}

	wg.Wait()
}
