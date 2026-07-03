# Welcome to my *Blog Aggregator*: Gator!

## DISCLAIMER: This is a [boot.dev](https://www.boot.dev) project, so, much credit to them.

**In order to use this program, you must have these two programs installed**:
* Postgres
* Go

To install Gator, please run this:
`go install https://github.com/Mr-Techo-Tarun-15/blog_aggregator`

To register yourself and login, please you can use the `login` and register commands.
Both commands require a username of your picking.

`go run . login <username>` *<> is NOT in the command itself!*
`go run . resiger <username>` *<> is NOT in the command itself!*

Now, this wouln't be very useful if we couldn't do anything other then login or register.
So of course, there are some commands.

If you ever get stuck, feel free to return here to see which commands may help!

* `reset`: clears the entire database, removing all content for a fresh start! This can't be undone, so use with caution!
* `users`: lists all the registered users in the database, specifying the current one.
* `agg`: Creates a new post for the current user and prints all the content of all previous blogs.
    1. **This command should be ran in the background as it pairs with the `browse` command**
    2. This command has one paramter: *time_between_reqs*, it's a time.Time, so it's 1s, 1m, 1h, etc.
* `addfeed`: Creates a new feed for the current user.
    1. Two arguemnts are needed: "Feed name" and "URL".
* `feeds`: Lists all the feeds of the current user.
* `follow`: Makes a user 'follow' the posts of another.
    1. This command needs one argument: "URL"
* `following`: Lists all the users whose posts the current user is following.
* `unfollow`: Make a user 'unfollow' the posts of an already-followed user.
    1. This command needs one argument: "URL"
* `browse`: Pair with this `agg` command, simply prints all the posts of other users in the database.
    1. This command has one *optional* argument: the amount of feeds returned as a number.

To execute a command, it should be like this:
`blog_aggregator <command> <argument (if there is one)>` *<> is NOT in the command itself!*
