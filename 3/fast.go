package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"hw3/marshaller"

	"github.com/mailru/easyjson"
)

// вам надо написать более быструю оптимальную этой функции
func FastSearch(out io.Writer) {
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)

	seenBrowsersBuilder := strings.Builder{}
	uniqueBrowsers := 1
	scannedLines := -1
	foundUsersBuilder := strings.Builder{}

	for scanner.Scan() {
		scannedLines++
		user := &marshaller.User{}
		err := easyjson.Unmarshal(scanner.Bytes(), user)
		if err != nil {
			panic(err)
		}

		isAndroid := false
		isMSIE := false

		for _, browser := range user.Browsers {
			if ok := strings.Contains(browser, "Android"); ok {
				isAndroid = true
				if !strings.Contains(seenBrowsersBuilder.String(), browser) {
					seenBrowsersBuilder.WriteString(browser)
					uniqueBrowsers++
				}
			}
			if ok := strings.Contains(browser, "MSIE"); ok {
				isMSIE = true
				if !strings.Contains(seenBrowsersBuilder.String(), browser) {
					seenBrowsersBuilder.WriteString(browser)
					uniqueBrowsers++
				}
			}
		}

		if !(isAndroid && isMSIE) {
			continue
		}

		email := strings.ReplaceAll(user.Email, "@", " [at] ")
		foundUsersBuilder.WriteString(fmt.Sprintf("[%d] %s <%s>\n", scannedLines, user.Name, email))
	}

	fmt.Fprintln(out, "found users:\n"+foundUsersBuilder.String())
	fmt.Fprintln(out, "Total unique browsers", uniqueBrowsers)
}
