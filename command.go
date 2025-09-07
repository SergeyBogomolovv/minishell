package minishell

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// NewCommand создает новую команду
func NewCommand(name string, args []string) Command {
	return Command{name: name, args: args}
}

// Command представляет команду для выполнения
type Command struct {
	name string
	args []string

	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// Name возвращает имя команды
func (c Command) Name() string {
	return c.name
}

// SetIO устанавливает входные и выходные потоки для команды
func (c *Command) SetIO(stdin io.Reader, stdout io.Writer, stderr io.Writer) {
	c.Stdin = stdin
	c.Stdout = stdout
	c.Stderr = stderr
}

// IsBuiltin проверяет, является ли команда встроенной
func (c Command) IsBuiltin() bool {
	switch c.name {
	case "cd", "pwd", "echo", "kill", "ps":
		return true
	default:
		return false
	}
}

// External возвращает внешнюю команду
func (c Command) External() *exec.Cmd {
	cmd := exec.Command(c.name, c.args...)
	cmd.Stdin = c.Stdin
	cmd.Stdout = c.Stdout
	cmd.Stderr = c.Stderr
	return cmd
}

// RunBuiltin выполняет встроенную команду синхронно
func (c Command) RunBuiltin() {
	switch c.name {
	case "cd":
		path := ""
		if len(c.args) > 0 {
			path = c.args[0]
		} else {
			path = os.Getenv("HOME")
		}
		if path == "" {
			fmt.Fprintln(c.Stderr, "cd: no path")
			return
		}
		if !filepath.IsAbs(path) {
			cwd, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(c.Stderr, "cd:", err)
				return
			}
			path = filepath.Join(cwd, path)
		}
		if err := os.Chdir(path); err != nil {
			fmt.Fprintln(c.Stderr, "cd:", err)
		}

	case "pwd":
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(c.Stderr, err)
			return
		}
		fmt.Fprintln(c.Stdout, cwd)

	case "echo":
		fmt.Fprintln(c.Stdout, strings.Join(c.args, " "))

	case "kill":
		if len(c.args) < 1 {
			fmt.Fprintln(c.Stderr, "kill: usage: kill <pid>")
			return
		}
		pid, err := strconv.Atoi(c.args[0])
		if err != nil {
			fmt.Fprintln(c.Stderr, "kill: bad pid")
			return
		}
		proc, err := os.FindProcess(pid)
		if err != nil {
			fmt.Fprintln(c.Stderr, "kill:", err)
			return
		}
		if err := proc.Signal(os.Interrupt); err != nil {
			fmt.Fprintln(c.Stderr, "kill:", err)
		}

	case "ps":
		command := exec.Command("ps", c.args...)
		command.Stdin = c.Stdin
		command.Stdout = c.Stdout
		command.Stderr = c.Stderr
		if err := command.Run(); err != nil {
			fmt.Fprintln(c.Stderr, err)
		}
	}
}
