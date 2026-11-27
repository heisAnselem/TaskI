package internal

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/heisAnselem/TaskI/internal/task"
)

// custom flag.typeVar function for my Status type
func StatusVar(fs *flag.FlagSet, p *task.Status, name string, value task.Status, usage string) {
	*p = value
	fs.Var(p, name, usage)
}

// FormatTask formats the tasks listed in a slice and prints to the terminal
func FormatTask(tasks []task.Task) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	fmt.Fprintln(w, "      TASK         ")
	fmt.Fprintln(w, "-------------------")
	// column headers
	fmt.Fprintln(w, "Id\tDescription\tStatus\tCreatedAt\tUpdatedAt\t")
	fmt.Fprintln(w, "--\t-----------\t------\t---------\t---------\t")

	//data rows
	for _, task := range tasks {
		s := fmt.Sprintf("%d\t%s\t%s\t%s\t%s\t", task.Id, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
		fmt.Fprintln(w, s)
	}
	w.Flush()
}
