package main

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"

	clipboard "github.com/tiagomelo/go-clipboard/clipboard"
)

type Options struct {
	User       string
	Host       string
	Service    string
	Counter    int
	ChunkCount int
	ChunkSize  int
	Separator  string
	Numeric    bool
	Copy       bool
	Verbose    bool
}

func getBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

func getSum256(input string) []byte {
	hash := sha256.Sum256([]byte(input))
	return hash[:]
}

func resolveHost(host string) (string, error) {
	ips, err := net.LookupIP(host)
	if err != nil {
		return "", fmt.Errorf("host lookup error: %w", err)
	}
	if len(ips) == 0 {
		return "", errors.New("no IP addresses found for host")
	}
	return ips[0].String(), nil
}

func getMasterPhrase() (string, error) {
	encoded := os.Getenv("DPG_PHRASE")
	if encoded == "" {
		return "", errors.New("environment variable DPG_PHRASE not set")
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("phrase decode error: %w", err)
	}
	return string(decoded), nil
}

func GeneratePassword(opt Options) (string, error) {
	phrase, err := getMasterPhrase()
	if err != nil {
		return "", err
	}
	phraseHash := getSum256(phrase)

	host := opt.Host
	if host != "" && !opt.Numeric {
		resolved, err := resolveHost(host)
		if err != nil {
			return "", err
		}
		host = resolved
	}

	src := []string{
		opt.User,
		host,
		opt.Service,
		fmt.Sprintf("%d", opt.Counter),
		fmt.Sprintf("%x", phraseHash),
	}

	fullString := strings.Join(src, ";")
	sum := getSum256(fullString)
	b64Str := getBase64(sum)

	reAlnum := regexp.MustCompile("[0-9A-Za-z]+")
	alnumMatch := reAlnum.FindAllString(b64Str, -1)
	cleanStr := strings.Replace(strings.Join(alnumMatch, " "), " ", "", -1)

	reChunk := regexp.MustCompile(fmt.Sprintf("[0-9A-Za-z]{%v}", opt.ChunkSize))
	chunks := reChunk.FindAllString(cleanStr, -1)

	if len(chunks) < opt.ChunkCount {
		return "", errors.New("not enough data to generate requested number of chunks")
	}

	password := strings.Join(chunks[:opt.ChunkCount], opt.Separator)
	
	if opt.Verbose {
		fmt.Printf("Source: %s;%d\n", fullString, opt.ChunkCount)
	}

	return password, nil
}

func main() {
	var opt Options

	flag.StringVar(&opt.User, "u", "", "Username")
	flag.StringVar(&opt.Host, "d", "", "Host")
	flag.StringVar(&opt.Service, "s", "ssh", "Service")
	flag.IntVar(&opt.ChunkCount, "l", 3, "Number of chunks")
	flag.IntVar(&opt.Counter, "m", 0, "Counter")
	flag.StringVar(&opt.Separator, "p", "-", "Separator")
	flag.IntVar(&opt.ChunkSize, "k", 4, "Chunk size")
	flag.BoolVar(&opt.Numeric, "n", false, "Don't lookup IP")
	flag.BoolVar(&opt.Copy, "c", false, "Copy to clipboard")
	flag.BoolVar(&opt.Verbose, "v", false, "Verbose output")

	flag.Parse()

	if opt.Host == "" {
		if idx := strings.LastIndex(opt.User, "@"); idx != -1 {
			opt.Host = opt.User[idx+1:]
			opt.User = opt.User[:idx]
		}
	}

	pass, err := GeneratePassword(opt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if opt.Copy {
		c := clipboard.New()
		if err := c.CopyText(pass); err != nil {
			fmt.Fprintf(os.Stderr, "Clipboard error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Copied into clipboard.")
	} else {
		fmt.Println(pass)
	}
}