// Package breach checks passwords against Have I Been Pwned using k-anonymity:
// only the first 5 hex characters of the SHA-1 hash ever leave the machine.
package breach

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// BaseURL is the range endpoint (overridable in tests).
var BaseURL = "https://api.pwnedpasswords.com/range/"

var client = &http.Client{Timeout: 15 * time.Second}

// Count returns how many times the password appears in known breaches (0 = not found).
func Count(ctx context.Context, password string) (int, error) {
	sum := sha1.Sum([]byte(password))
	h := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix, suffix := h[:5], h[5:]
	req, err := http.NewRequestWithContext(ctx, "GET", BaseURL+prefix, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Add-Padding", "true") // hides the real result size
	req.Header.Set("User-Agent", "ferrolho")
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("sem conexão com o serviço de vazamentos")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("serviço de vazamentos respondeu HTTP %d", resp.StatusCode)
	}
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if i := strings.IndexByte(line, ':'); i > 0 && strings.EqualFold(line[:i], suffix) {
			n, _ := strconv.Atoi(strings.TrimSpace(line[i+1:]))
			return n, nil
		}
	}
	return 0, sc.Err()
}
