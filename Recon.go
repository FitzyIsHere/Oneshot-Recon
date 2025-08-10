/*
Oneshot-Recon – Toolkit recon automation
Copyright (C) 2025 Fitzy <zamawipan@gmail.com>

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.
*/


package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/term"
)

var (
	target        = flag.String("d", "", "Target domain (required)")
	resume        = flag.Bool("resume", false, "Resume from last run")
	threads       = flag.Int("t", 200, "Concurrent threads")
	withSubfinder = flag.Bool("subfinder", true, "Run subdomain enumeration")
	withHttpx     = flag.Bool("httpx", true, "Probe alive hosts")
	withNuclei    = flag.Bool("nuclei", true, "Run nuclei templates")
	withDalfox    = flag.Bool("dalfox", true, "Run dalfox XSS scan")
	withKatana    = flag.Bool("katana", true, "Run katana crawler")
	outDir        string
)

/* ---------- MAIN ---------- */
func main() {
	flag.Parse()
	if *target == "" {
		log.Fatal("-d domain required")
	}

	flag.Parse()
	if *target == "" {
		log.Fatal("-d domain required")
	}

	// ---------- INTERACTIVE PDCP API KEY ----------
	const pdcpURL = "https://cloud.projectdiscovery.io"
	const assetsURL = "https://cloud.projectdiscovery.io/assets"

	if *withNuclei {
		api := os.Getenv("PDCP_API_KEY")
		if api == "" {
			fmt.Println("\033[1;33m[!] PDCP API KEY not found.\033[0m")
			fmt.Printf("\033[1;36m[+] Get your FREE key at %s\n\033[0m", pdcpURL)

			// Detect shell RC file
			shell := os.Getenv("SHELL")
			var rcFile string
			if strings.Contains(shell, "zsh") {
				rcFile = filepath.Join(os.Getenv("HOME"), ".zshrc")
			} else {
				rcFile = filepath.Join(os.Getenv("HOME"), ".bashrc")
			}

			// Prompt for key (hidden input)
			fmt.Print("\033[1;36m[+] Paste your PDCP API key (hidden): \033[0m")
			byteKey, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Println() // newline after ENTER
			if err != nil || len(byteKey) == 0 {
				fmt.Println("\033[1;31m[-] No key provided – skipping nuclei.\033[0m")
				*withNuclei = false // disable nuclei step
			} else {
				key := strings.TrimSpace(string(byteKey))

				// export for current process
				_ = os.Setenv("PDCP_API_KEY", key)

				// append to rc file
				line := fmt.Sprintf("export PDCP_API_KEY=%s", key)
				f, _ := os.OpenFile(rcFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
				fmt.Fprintf(f, "\n%s  # added by recon-toolkit\n", line)
				f.Close()

				fmt.Printf("\033[1;32m[+] Key saved to %s and active.\033[0m\n", rcFile)
				fmt.Printf("\033[1;36m[+] Results will appear at %s\n\033[0m", assetsURL)
			}
		}
	}
	// --------------------------------------------------------

	outDir = filepath.Join("out", *target, time.Now().Format("2006-01-02_15-04-05"))
	if *resume {
		outDir = latestRunDir(*target)
	}
	_ = os.MkdirAll(outDir, 0755)
	fmt.Printf("[+] Output: %s\n", outDir)

	var wg sync.WaitGroup

	// 1. Subfinder
	if *withSubfinder {
		wg.Add(1)
		go func() {
			defer wg.Done()
			subs := subEnum(*target)
			writeLines(subs, "all_subs.txt")
		}()
		wg.Wait()
	}

	// 2. httpx
	if *withHttpx {
		wg.Add(1)
		go func() {
			defer wg.Done()
			execHttpx()
		}()
		wg.Wait()
	}

	// 3. nuclei
	if *withNuclei {
		wg.Add(1)
		go func() {
			defer wg.Done()
			execNuclei()
		}()
		wg.Wait()
	}

	// 4. dalfox
	if *withDalfox {
		wg.Add(1)
		go func() {
			defer wg.Done()
			execDalfox()
		}()
		wg.Wait()
	}

	// 5. katana
	if *withKatana {
		wg.Add(1)
		go func() {
			defer wg.Done()
			execKatana()
		}()
		wg.Wait()
	}

	// 6. Open VS Code
	exec.Command("code", outDir).Start()
}

/* ---------- SUBFINDER (library) ---------- */
func subEnum(domain string) []string {
	out := filepath.Join(outDir, "all_subs.txt")
	cmd := exec.Command(
		"subfinder",
		"-d", domain,
		"-o", out,
		"-silent",
		"-t", strconv.Itoa(*threads),
	)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Println("subfinder:", err)
		return nil
	}
	return readLines("all_subs.txt")
}

/* ---------- HTTPX (exec) ---------- */
func execHttpx() {
	cmd := exec.Command("httpx",
		"-l", filepath.Join(outDir, "all_subs.txt"),
		"-o", filepath.Join(outDir, "alive.txt"),
		"-threads", "10",
		"-rate-limit", "1", // 1 req/detik (bukan -delay)
		"-dashboard",
		"-silent",
		"-H", "User-Agent: Mozilla/5.0 (Windows NT 10.0; rv:102.0) Gecko/20100101 Firefox/102.0",
		// "-proxy", "http://127.0.0.1:8080",
		// ==================
	)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
}

/* ---------- NUCLEI (exec) ---------- */
func execNuclei() {
	cmd := exec.Command("nuclei",
		"-l", filepath.Join(outDir, "alive.txt"),
		"-o", filepath.Join(outDir, "nuclei_report.txt"),
		"-t", filepath.Join(os.Getenv("HOME"), "nuclei-templates"),
		"-c", "10",
		"-silent",
		"-H", "User-Agent: Mozilla/5.0 (Windows NT 10.0; rv:102.0) Gecko/20100101 Firefox/102.0",
		// ==================
	)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
}

/* ---------- DALFOX (exec) ---------- */
func execDalfox() {
	cmd := exec.Command("dalfox",
		"file", filepath.Join(outDir, "alive.txt"),
		"-o", filepath.Join(outDir, "dalfox_out.txt"),
		"-S",              // skip headless browser
		"--delay", "1000", // 1 detik tiap payload
		"--worker", "5", // 5 worker doang
		"--user-agent", "Mozilla/5.0 (Windows NT 10.0; rv:102.0) Gecko/20100101 Firefox/102.0",
		// "-proxy", "http://127.0.0.1:8080",
		// ==================
	)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
}

/* ---------- KATANA (exec) ---------- */
func execKatana() {
	cmd := exec.Command("katana",
		"-list", filepath.Join(outDir, "alive.txt"),
		"-o", filepath.Join(outDir, "katana_endpoints.txt"),
		"-d", "2",
		"-c", "10",
		"-silent",
		"-delay", "1", // 1000 ms = 1 detik
		"-H", "User-Agent: Mozilla/5.0 (Windows NT 10.0; rv:102.0) Gecko/20100101 Firefox/102.0",
		// "-proxy", "http://127.0.0.1:8080",
		// ==================
	)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	_ = cmd.Run()
}

/* ---------- UTIL ---------- */
func writeLines(lines []string, file string) {
	f, _ := os.Create(filepath.Join(outDir, file))
	defer f.Close()
	for _, l := range lines {
		fmt.Fprintln(f, l)
	}
}
func readLines(file string) []string {
	f, _ := os.Open(filepath.Join(outDir, file))
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}
func latestRunDir(domain string) string {
	dirs, _ := filepath.Glob(filepath.Join("out", domain, "*"))
	if len(dirs) == 0 {
		log.Fatal("no previous run to resume")
	}
	return dirs[len(dirs)-1]
}
