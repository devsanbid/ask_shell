package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

func confirm(stdin io.Reader, stdout io.Writer, dangerous bool) (bool, error) {
	if dangerous {
		fmt.Fprint(stdout, "This looks dangerous.\nType yes to run: ")
	} else {
		fmt.Fprint(stdout, "Run this command? [y/N] ")
	}

	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && len(strings.TrimSpace(line)) == 0 {
		return false, err
	}
	answer := strings.TrimSpace(strings.ToLower(line))
	if dangerous {
		return answer == "yes", nil
	}
	return answer == "y" || answer == "yes", nil
}
