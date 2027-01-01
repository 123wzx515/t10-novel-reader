// Run the same file from each revision's device directory:
//
//	go run /absolute/path/to/reader/testdata/layout.go > layout.txt
//
// Compare the two outputs. Each line identifies one input and the digest
// of all exported book fields (including page and line data), or an error.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"

	"novelreader/reader"
)

func main() {
	fonts, err := reader.NewFontSet()
	if err != nil {
		panic(err)
	}
	rnd := rand.New(rand.NewSource(825))
	choices := []rune("【（（「『‘《《》“”，……  ：。—\r \n\t   中文Aa'012345898xmb   ABCDE123456中文写作标点。🌟Ｚ")
	for n := 0; n < 2000; n++ {
		s := reader.Settings{FontSize: 14 + rnd.Intn(17), LineGap: rnd.Intn(13)}
		face, err := fonts.Face(s.FontSize)
		if err != nil {
			panic(err)
		}
		var buf strings.Builder
		if n%2 == 0 {
			buf.WriteString("\ufeff序章\r\n")
		}
		for i := rnd.Intn(1000); i > 0; i-- {
			buf.WriteRune(choices[rnd.Intn(len(choices))])
		}
		if n%5 == 0 {
			buf.WriteString(strings.Repeat("A", rnd.Intn(300)))
		}
		if n%7 == 0 {
			buf.WriteString(strings.Repeat("（", rnd.Intn(100)))
		}
		if n%9 == 0 {
			buf.WriteString("\xff\xff")
		}
		raw := []byte(buf.String())
		book, err := reader.BuildBook("ID", "标题", "作者", raw, face, s)
		fmt.Printf("%04d %d/%d %x ", n, s.FontSize, s.LineGap, sha256.Sum256(raw))
		if err != nil {
			fmt.Println(err)
			continue
		}
		data, err := json.Marshal(book)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%x\n", sha256.Sum256(data))
	}
}
