package weread

import (
	"crypto/md5"
	"encoding/hex"
	"regexp"
	"strconv"
)

var digits = regexp.MustCompile(`^\d*$`)

// encodeID encodes a book or chapter ID as WeRead's web reader writes it
// in its URLs (after the MIT-licensed obsidian-weread-plugin).
func encodeID(id string) string {
	sum := md5hex(id)
	kind, parts := "4", []string(nil)
	if digits.MatchString(id) {
		kind = "3"
		for i := 0; i < len(id); i += 9 {
			n, _ := strconv.ParseInt(id[i:min(i+9, len(id))], 10, 64)
			parts = append(parts, strconv.FormatInt(n, 16))
		}
	} else {
		h := ""
		for _, r := range id {
			h += strconv.FormatInt(int64(r), 16)
		}
		parts = []string{h}
	}
	s := sum[:3] + kind + "2" + sum[len(sum)-2:]
	for j, p := range parts {
		n := strconv.FormatInt(int64(len(p)), 16)
		if len(n) == 1 {
			n = "0" + n
		}
		s += n + p
		if j < len(parts)-1 {
			s += "g"
		}
	}
	if len(s) < 20 {
		s += sum[:20-len(s)]
	}
	return s + md5hex(s)[:3]
}

func md5hex(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

// ReaderURL is the book's page in WeRead's web reader.
func ReaderURL(bookID string) string {
	return "https://weread.qq.com/web/reader/" + encodeID(bookID)
}
