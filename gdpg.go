package main

import (
	//"log"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"os"
	"net"
	"flag"
	"strings"
	"regexp"
	clipboard "github.com/tiagomelo/go-clipboard/clipboard"
)

// err := clipboard.Init()
// if err != nil {
// 	panic(err)
// }

func getSum256(t string) []byte {
	s := sha256.Sum256([]byte(t))
	return s[0:]
}

func getBase64(t []byte) string {
	return base64.StdEncoding.EncodeToString(t)
}

func getIP(t string) string {
	ip, err := net.LookupIP(t)
	if err != nil {
		fmt.Println("Host error:", err)
		os.Exit(301)
	}
	return ip[0].String()
}

func getDP() (result string) {
	var d string
	if dp := os.Getenv("DPG_PHRASE"); dp != "" {
		decode, err := base64.StdEncoding.DecodeString(dp)
		if err != nil {
			fmt.Println("Phrase decode error:", err)
			os.Exit(202)
		} else {
			d = string(decode)
		}
	} else {
		fmt.Println("Phrase not set.")
		os.Exit(201)
	}
	return d
}

func main() {
	var user    string
	var host    string
	var service string
	var noc  	int
	var counter int
	var sep     string
	var chunk   int
	var delim   string
	var numeric bool
	var verbose bool
	var copy2c  bool
	var phrase  []byte

	delim = ";"

	if len(os.Args[1:]) < 1 {
		os.Exit(100)
	}

	flag.StringVar(&user,    "u",    "", "Username")
	flag.StringVar(&host,    "d",    "", "Host")
	flag.StringVar(&service, "s", "ssh", "Service")
	flag.IntVar(&noc,        "l",     3, "Number of chunks")
	flag.IntVar(&counter,    "m",     0, "Counter")
	flag.StringVar(&sep,     "p",   "-", "Separator")
	flag.IntVar(&chunk,      "k",     4, "Chunk size")
	flag.BoolVar(&numeric,   "n", false, "Don't lookup")
	flag.BoolVar(&copy2c,    "c", false, "Copy to clipboard")
	flag.BoolVar(&verbose,   "v", false, "Verbose")

	flag.Usage = func() {
		fmt.Printf("Usage:\n")
		fmt.Printf("  gdpg -s ssh -u username -d host\n")
		fmt.Printf("  gdpg -u username@host\n\n")
		fmt.Printf("Parameters:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	phrase = getSum256(getDP())

	if host == "" {
		//if strings.Contains(user, "@") {
		//u, h, found := strings.Cut(user, "@")
		//if found {
		//    user = u
		//    host = h
		//}
		if lid := strings.LastIndex(user, "@"); lid != -1 {
			host = user[lid+1:]
			user = user[:lid]
		}
	}

	if host != "" && !numeric {
		host = getIP(host)
	}

	src := []string{
		fmt.Sprintf("%s",user),
		fmt.Sprintf("%s",host),
		fmt.Sprintf("%s",service),
		fmt.Sprintf("%d",counter),
		fmt.Sprintf("%x",phrase),
	}

	t := strings.Join(src, delim)

	sum := getSum256(t)

	bstr := getBase64(sum)

	r := regexp.MustCompile("[0-9A-Za-z]+")

	rstr := r.FindAllString(bstr, -1)
	ststr := strings.Replace(strings.Join(rstr, " "), " ", "", -1)

	//rr := regexp.MustCompile(`[0-9A-Za-z]{4}`)
	rr := regexp.MustCompile(fmt.Sprintf("[0-9A-Za-z]{%v}",chunk))
	spstr := rr.FindAllString(ststr, -1)

	//fmt.Printf("bstr:  %s\n", bstr)
	//fmt.Printf("rstr:  %s\n", rstr)
	//fmt.Printf("ststr: %s\n", ststr)
	//fmt.Printf("spstr: %s\n", spstr)

	sl := spstr[:noc]

	pass := strings.Join(sl, sep)

	if verbose {
		fmt.Printf("src  : %s%s%d\n", t, delim, noc)
		fmt.Printf("pass : %s\n", pass)
	} else {
		if copy2c {
			c := clipboard.New()
			if err := c.CopyText(pass); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			// fmt.Printf("text \"%s\" was copied into clipboard. Paste it elsewhere.\n", text)
			fmt.Printf("Copied into clipboard.\n")
		} else {
			fmt.Printf("%s\n", pass)
		}
	}

}
