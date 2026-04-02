package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/flowbot/internal/services"
)

var scheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "Manage recurring task schedules",
	Long:  "List, add, remove, or manually trigger scheduled FlowBot commands.",
	RunE: func(cmd *cobra.Command, args []string) error {
		listFlag, _ := cmd.Flags().GetBool("list")
		addName, _ := cmd.Flags().GetString("add")
		removeName, _ := cmd.Flags().GetString("remove")
		runName, _ := cmd.Flags().GetString("run")
		command, _ := cmd.Flags().GetString("command")
		cronExpr, _ := cmd.Flags().GetString("cron")

		sched := services.NewScheduler(db)
		out := cmd.OutOrStdout()

		switch {
		case addName != "":
			if command == "" || cronExpr == "" {
				return fmt.Errorf("--command and --cron are required when adding a schedule")
			}
			if err := sched.Add(addName, command, cronExpr); err != nil {
				return err
			}
			fmt.Fprintf(out, "Schedule %q added\n", addName)

		case removeName != "":
			if err := sched.Remove(removeName); err != nil {
				return err
			}
			fmt.Fprintf(out, "Schedule %q removed\n", removeName)

		case runName != "":
			result, err := sched.Run(runName)
			if err != nil {
				return err
			}
			fmt.Fprintln(out, result)

		case listFlag:
			schedules, err := sched.List()
			if err != nil {
				return err
			}
			if len(schedules) == 0 {
				fmt.Fprintln(out, "No schedules configured.")
				return nil
			}
			fmt.Fprintf(out, "%-20s %-35s %-18s %-8s\n", "NAME", "COMMAND", "CRON", "ACTIVE")
			fmt.Fprintf(out, "%-20s %-35s %-18s %-8s\n", "----", "-------", "----", "------")
			for _, s := range schedules {
				active := "yes"
				if !s.IsActive {
					active = "no"
				}
				fmt.Fprintf(out, "%-20s %-35s %-18s %-8s\n", s.Name, s.Command, s.CronExpr, active)
			}

		default:
			// Default to list.
			return cmd.Help()
		}

		return nil
	},
}

func init() {
	scheduleCmd.Flags().BoolP("list", "l", false, "list all schedules")
	scheduleCmd.Flags().String("add", "", "add a new schedule with this name")
	scheduleCmd.Flags().String("remove", "", "remove a schedule by name")
	scheduleCmd.Flags().String("run", "", "manually trigger a schedule by name")
	scheduleCmd.Flags().String("command", "", "command to schedule (used with --add)")
	scheduleCmd.Flags().String("cron", "", "cron expression (used with --add)")
	rootCmd.AddCommand(scheduleCmd)
}
