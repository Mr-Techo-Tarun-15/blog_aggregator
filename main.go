package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"

	commandHandling "github.com/Mr-Techo-Tarun-15/blog_aggregator/internal/command_handling"
	"github.com/Mr-Techo-Tarun-15/blog_aggregator/internal/config"
	"github.com/Mr-Techo-Tarun-15/blog_aggregator/internal/database"
)

const dbURL = "postgres://theencryptedmr.tarun.14:@localhost:5432/gator?sslmode=disable"

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	cmdState := commandHandling.State{Cfg: &cfg}
	commands := commandHandling.Commands{}
	(&commands).Register("login", commandHandling.HandlerLogin)

	inputArgs := os.Args

	if len(inputArgs) < 2 {
		fmt.Println(fmt.Errorf("missing arguments"))
		os.Exit(1)
		return
	}

	cmdCommand := commandHandling.Command{
		Name:      inputArgs[1],
		Arguments: inputArgs[2:],
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
		return
	}

	dbQueries := database.New(db)
	cmdState.Db = dbQueries

	(&commands).Register("register", commandHandling.HandlerRegister)
	(&commands).Register("reset", commandHandling.HandlerReset)
	(&commands).Register("users", commandHandling.HandlerUsers)
	(&commands).Register("agg", commandHandling.HandlerAgg)
	(&commands).Register("addfeed", commandHandling.MiddlewareLoggedIn(commandHandling.HandlerAddfeed))
	(&commands).Register("feeds", commandHandling.HandlerFeeds)
	(&commands).Register("follow", commandHandling.MiddlewareLoggedIn(commandHandling.HandlerFollow))
	(&commands).Register("following", commandHandling.MiddlewareLoggedIn(commandHandling.HandlerFollowing))
	(&commands).Register("unfollow", commandHandling.MiddlewareLoggedIn(commandHandling.HandlerUnfollow))
	(&commands).Register("browse", commandHandling.HandlerBrowse)

	err = commands.Run(&cmdState, cmdCommand)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
		return
	}

}
