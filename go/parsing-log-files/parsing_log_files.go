package parsinglogfiles

import (
	"fmt"
	"regexp"
	"strings"
)

func IsValidLine(text string) bool {
	re, err := regexp.Compile(`^\[(TRC|DBG|INF|WRN|ERR|FTL)\]`)
	if err != nil {
		panic(err)
	}
	return re.MatchString(text)
}

func SplitLogLine(text string) []string {
	re, err := regexp.Compile(`\b<[=\*-~]*>`)
	if err != nil {
		panic(err)
	}
	return re.Split(text, -1)
}

func CountQuotedPasswords(lines []string) (count int) {
	re, err := regexp.Compile(`\".*(p|P)(a|A)(s|S)(s|S)(w|W)(o|O)(r|R)(d|D).*\"`)
	if err != nil {
		panic(err)
	}
	for _, line := range lines {
		if re.MatchString(line) {
			count += 1
		}
	}
	return
}

func RemoveEndOfLineText(text string) string {
	re, err := regexp.Compile(`(\w*)end-of-line\d*(\w*)`)
	if err != nil {
		panic(err)
	}
	return strings.Join(re.Split(text, -1), "")
}

func TagWithUserName(lines []string) (result []string) {
	re, err := regexp.Compile(`User\s+(\w+)`)
	if err != nil {
		panic(err)
	}
	for _, line := range lines {
		if re.MatchString(line) {
			parsed := re.FindString(line)
			re := regexp.MustCompile(`\s+`)
			username := strings.Split(re.ReplaceAllString(parsed, " "), " ")[1]
			result = append(result, fmt.Sprintf("[USR] %s %s", username, line))
		} else {
			result = append(result, line)
		}
	}
	return
}
