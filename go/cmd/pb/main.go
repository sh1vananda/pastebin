package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
    "os/exec"
    "runtime"

)

type createResp struct {
	ID        string   `json:"id"`
	URLs      []string `json:"urls"`
	ExpiresAt int64    `json:"expiresAt"`
}

func lanURLs(port int) []string {
	urls := []string{fmt.Sprintf("http://localhost:%d", port)}
	ifaces, _ := net.Interfaces()
	seen := map[string]bool{}
	for _, ifc := range ifaces {
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() { continue }
			ip = ip.To4()
			if ip == nil { continue }
			s := fmt.Sprintf("http://%s:%d", ip.String(), port)
			if !seen[s] { urls = append(urls, s); seen[s] = true }
		}
	}
	return urls
}

func main() {
	port := flag.Int("port", 7777, "server port")
	flag.Parse()
	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: pb [-port 7777] <file|->")
		os.Exit(2)
	}
	file := args[0]

	var content []byte
	var err error
	if file == "-" {
		content, err = io.ReadAll(os.Stdin)
		if err != nil { log.Fatal(err) }
	} else {
		p, _ := filepath.Abs(file)
		content, err = os.ReadFile(p)
		if err != nil { log.Fatal(err) }
	}

	payload := map[string]any{
		"content": string(content),
	}
	b, _ := json.Marshal(payload)
	resp, err := http.Post(fmt.Sprintf("http://localhost:%d/api/pastes", *port), "application/json", bytes.NewReader(b))
	if err != nil { log.Fatal(err) }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("server responded %d: %s", resp.StatusCode, string(body))
	}
	var cr createResp
	if err := json.NewDecoder(resp.Body).Decode(&cr); err != nil { log.Fatal(err) }

	url := cr.URLs[0]
	if err := copyToClipboard(url); err == nil {
		fmt.Println("URL copied to clipboard:", url)
	} else {
		fmt.Println("URL:", url)
	}
	fmt.Println("Other LAN URLs:")
	for _, u := range lanURLs(*port) {
		fmt.Println(" -", fmt.Sprintf("%s/p/%s", u, cr.ID))
	}
}

func copyToClipboard(s string) error {
    switch runtime.GOOS {
    case "windows":
        // Use PowerShell Set-Clipboard to avoid encoding/pipe quirks
        cmd := exec.Command("powershell", "-NoProfile", "-Command", "Set-Clipboard -Value @'\n"+s+"\n'@")
        return cmd.Run()
    case "darwin":
        cmd := exec.Command("pbcopy")
        cmd.Stdin = bytes.NewBufferString(s)
        return cmd.Run()
    default:
        // Try xclip, then xsel
        if _, err := exec.LookPath("xclip"); err == nil {
            cmd := exec.Command("xclip", "-selection", "clipboard")
            cmd.Stdin = bytes.NewBufferString(s)
            return cmd.Run()
        }
        if _, err := exec.LookPath("xsel"); err == nil {
            cmd := exec.Command("xsel", "--clipboard", "--input")
            cmd.Stdin = bytes.NewBufferString(s)
            return cmd.Run()
        }
        return fmt.Errorf("no clipboard utility found")
    }
}
