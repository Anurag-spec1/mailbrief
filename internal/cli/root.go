package cli

import (
	"fmt"
	"github.com/Anurag-spec1/mailbrief/internal/config"
	"github.com/Anurag-spec1/mailbrief/internal/gmail"
	"github.com/spf13/cobra"
)

func Execute() error {
	root := &cobra.Command{
		Use:   "mailbrief",
		Short: "Summarize your Gmail inbox with AI",
		Long: `MailBrief is a read-only CLI that summarizes recent Gmail threads
into an actionable daily briefing.`,
		SilenceUsage: true,
	}

	root.AddCommand(loginCmd())
	root.AddCommand(summarizeCmd())

	return root.Execute()
}

func loginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Gmail",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()

			auth := gmail.NewAuthenticator(
				cfg.CredentialsPath,
				cfg.TokenPath,
			)

			httpClient, err := auth.Client(cmd.Context())
			if err != nil {
				return err
			}

			if httpClient == nil {
				return fmt.Errorf("could not create Gmail HTTP client")
			}

			cmd.Println("✅ Successfully authenticated with Gmail.")
			cmd.Printf("Token saved to: %s\n", cfg.TokenPath)

			return nil
		},
	}
}

func summarizeCmd() *cobra.Command {
	var (
		since  string
		unread bool
		limit  int
	)

	cmd := &cobra.Command{
		Use:   "summarize",
		Short: "Create an inbox briefing",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()

			auth := gmail.NewAuthenticator(
				cfg.CredentialsPath,
				cfg.TokenPath,
			)

			httpClient, err := auth.Client(cmd.Context())
			if err != nil {
				return err
			}

			mailClient, err := gmail.NewClient(cmd.Context(), httpClient)
			if err != nil {
				return fmt.Errorf("could not create Gmail client: %w", err)
			}

			query := ""

			if unread {
				query = "is:unread"
			}

			_ = since

			messages, err := mailClient.ListUnreadMessages(cmd.Context(), limit)

			fmt.Println(query)
			
			if err != nil {
				return err
			}

			if len(messages) == 0 {
				cmd.Println("No unread messages found.")
				return nil
			}

			cmd.Printf("Found %d unread messages:\n\n", len(messages))

			for i, message := range messages {
				cmd.Printf("%d. %s\n", i+1, message.Subject)
				cmd.Printf("   From: %s\n", message.From)
				cmd.Printf("   Date: %s\n", message.Date.Format("2 Jan 2006, 3:04 PM"))
				cmd.Printf("   Snippet: %s\n\n", message.Snippet)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&since, "since", "24h", "Look-back duration, e.g. 24h or 7d")
	cmd.Flags().BoolVar(&unread, "unread", true, "Only include unread messages")
	cmd.Flags().IntVar(&limit, "limit", 30, "Maximum number of messages to process")

	return cmd
}
