package auth

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/claude-code-go/internal/config"
	"github.com/claude-code-go/internal/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/oauth2"
)

var AuthCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
	Long:  `Configure and manage Claude API authentication.`,
}

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login to Claude",
	Long: `Login to Claude using either API key or OAuth authentication.

Examples:
  claude auth login              # Interactive login
  claude auth login --api-key    # Login with API key
  claude auth login --oauth      # Login with OAuth`,
	Run: func(cmd *cobra.Command, args []string) {
		apiKeyFlag, _ := cmd.Flags().GetBool("api-key")
		oauthFlag, _ := cmd.Flags().GetBool("oauth")

		if apiKeyFlag {
			loginWithAPIKey()
		} else if oauthFlag {
			loginWithOAuth()
		} else {
			// 交互式选择
			reader := bufio.NewReader(os.Stdin)
			fmt.Println("Choose authentication method:")
			fmt.Println("1. API Key")
			fmt.Println("2. OAuth")
			fmt.Print("Enter choice [1-2]: ")
			
			choice, _ := reader.ReadString('\n')
			choice = strings.TrimSpace(choice)
			
			switch choice {
			case "1":
				loginWithAPIKey()
			case "2":
				loginWithOAuth()
			default:
				fmt.Println("Invalid choice")
				os.Exit(1)
			}
		}
	},
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logout from Claude",
	Run: func(cmd *cobra.Command, args []string) {
		if err := config.ClearAuth(); err != nil {
			fmt.Printf("Error logging out: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Successfully logged out")
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check authentication status",
	Run: func(cmd *cobra.Command, args []string) {
		auth := config.GetAuth()
		if auth == nil || auth.APIKey == "" {
			fmt.Println("Not authenticated")
			return
		}
		
		fmt.Println("Authenticated")
		if auth.Email != "" {
			fmt.Printf("Email: %s\n", auth.Email)
		}
		if auth.OrganizationID != "" {
			fmt.Printf("Organization: %s\n", auth.OrganizationID)
		}
	},
}

func init() {
	loginCmd.Flags().Bool("api-key", false, "Login with API key")
	loginCmd.Flags().Bool("oauth", false, "Login with OAuth")
	
	AuthCmd.AddCommand(loginCmd)
	AuthCmd.AddCommand(logoutCmd)
	AuthCmd.AddCommand(statusCmd)
}

func loginWithAPIKey() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your Claude API key: ")
	
	apiKey, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Error reading API key: %v\n", err)
		os.Exit(1)
	}
	
	apiKey = strings.TrimSpace(apiKey)
	
	if err := utils.ValidateAPIKey(apiKey); err != nil {
		fmt.Printf("Invalid API key: %v\n", err)
		os.Exit(1)
	}
	
	auth := &config.AuthConfig{
		APIKey: apiKey,
	}
	
	if err := config.SaveAuth(auth); err != nil {
		fmt.Printf("Error saving authentication: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("Successfully authenticated with API key")
}

func loginWithOAuth() {
	ctx := context.Background()
	
	// 配置OAuth
	oauthConfig := &oauth2.Config{
		ClientID:     viper.GetString("oauth_client_id"),
		ClientSecret: viper.GetString("oauth_client_secret"),
		Scopes:       []string{"openid", "profile", "email"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://claude.ai/oauth/authorize",
			TokenURL: "https://claude.ai/oauth/token",
		},
	}
	
	// 生成授权URL
	url := oauthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	
	fmt.Printf("Visit this URL to authenticate:\n%s\n\n", url)
	
	// 等待用户输入授权码
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter the authorization code: ")
	code, _ := reader.ReadString('\n')
	code = strings.TrimSpace(code)
	
	// 交换授权码获取token
	token, err := oauthConfig.Exchange(ctx, code)
	if err != nil {
		fmt.Printf("Error exchanging token: %v\n", err)
		os.Exit(1)
	}
	
	auth := &config.AuthConfig{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
	}
	
	if err := config.SaveAuth(auth); err != nil {
		fmt.Printf("Error saving authentication: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("Successfully authenticated with OAuth")
}
