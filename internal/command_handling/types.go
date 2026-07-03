package commandHandling

import (
	"fmt"

	"github.com/Mr-Techo-Tarun-15/blog_aggregator/internal/config"
	"github.com/Mr-Techo-Tarun-15/blog_aggregator/internal/database"
)

type State struct {
	Db  *database.Queries
	Cfg *config.Config
}

type Command struct {
	Name      string
	Arguments []string
}

type Commands struct {
	namesToHandlerFunctions map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
	if c.namesToHandlerFunctions == nil {
		return fmt.Errorf("commands do not exist, register some in 'main.go'")
	}

	executerFunc, cmdExists := c.namesToHandlerFunctions[cmd.Name]
	if !cmdExists {
		return fmt.Errorf("command does not exist")
	}

	anyError := executerFunc(s, cmd)
	if anyError != nil {
		return anyError
	}
	return anyError
}

func (c *Commands) Register(name string, f func(*State, Command) error) {
	if c.namesToHandlerFunctions == nil {
		c.namesToHandlerFunctions = make(map[string]func(*State, Command) error)
	}
	c.namesToHandlerFunctions[name] = f
}
