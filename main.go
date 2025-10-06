package main

import (
	"fmt"
	"os"
	"time"

	"github.com/fatih/color"
	"github.com/showwin/speedtest-go/speedtest"
)

func printBanner() {
	cyan := color.New(color.FgCyan).Add(color.Bold)
	cyan.Println(`
 ______   ______   ______   ______   ______   ______   ___   ___   ______   ______   ___   ___     
/_____/\ /_____/\ /_____/\ /_____/\ /_____/\ /_____/\ /__/\ /__/\ /_____/\ /_____/\ /___/\/__/\    
\::::_\/_\:::_ \ \\::::_\/_\::::_\/_\:::_ \ \\:::__\/ \::\ \\  \ \\::::_\/_\:::__\/ \::.\ \\ \ \   
 \:\/___/\\:(_) \ \\:\/___/\\:\/___/\\:\ \ \ \\:\ \  __\::\/_\ .\ \\:\/___/\\:\ \  __\:: \/_) \ \  
  \_::._\:\\: ___\/ \::___\/_\::___\/_\:\ \ \ \\:\ \/_/\\:: ___::\ \\::___\/_\:\ \/_/\\:. __  ( (  
    /____\:\\ \ \    \:\____/\\:\____/\\:\/.:| |\:\_\ \ \\: \ \\::\ \\:\____/\\:\_\ \ \\: \ )  \ \ 
    \_____\/ \_\/     \_____\/ \_____\/ \____/_/ \_____\/ \__\/ \::\/ \_____\/ \_____\/ \__\/\__\/ 
                                                                                                   
    🛰️  Network Speed CLI - Test your internet connection
`)
}

var Red = color.New(color.FgRed)

var Green = color.New(color.FgGreen)

var Blue = color.New(color.FgBlue)

var Yellow = color.New(color.FgYellow)

func exitOnFailure(msg string, val interface{}, err error) {
	Red.Printf("%s", &msg)
	if val != nil {
		Red.Printf(": %v", val)
	}
	if err != nil {
		Red.Printf("%v", err)
	}
	Red.Printf("\n")
	os.Exit(1)
}

func main() {
	printBanner()

	Blue.Println("🔍 Finding the best server...")

	user, err := speedtest.FetchUserInfo()
	if err != nil {
		exitOnFailure("❌ Failed to fetch user info", nil, err)
	}

	Green.Print("User: ")
	fmt.Println(user)

	serverList, err := speedtest.FetchServers()
	if err != nil {
		exitOnFailure("❌ Failed to fetch server list", nil, err)
	}

	targets, err := serverList.FindServer([]int{})
	if err != nil {
		exitOnFailure("❌ Failed to find server", nil, err)
	}

	for _, s := range targets {
		Yellow.Printf("📡 Testing server: %s (%s)\n", s.Host, s.Country)

		Blue.Print("⏱️  Ping: ")
		s.PingTest(func(t time.Duration) {
			fmt.Println("duration:", t)
		})
		Yellow.Println("📤 Downloading...")
		s.DownloadTest()
		color.Green("⬇️  Download Speed: %s\n", s.DLSpeed.String())

		Yellow.Println("📤 Uploading...")
		s.UploadTest()
		color.Magenta("⬆️  Upload Speed: %s\n", s.ULSpeed.String())
	}

	Blue.Println("✅ Test complete.")
}
