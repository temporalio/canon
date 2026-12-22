package orders

import (
	cryptorand "crypto/rand"
	"fmt"
	"path/filepath"
	"time"

	_ "example.org/project/shared/types"
)

var _ = time.Now()

func ambientInTestFile() {
	var input string
	_, _ = cryptorand.Int(nil, nil)
	_, _ = cryptorand.Prime(nil, 64)
	_, _ = cryptorand.Read(nil)
	_ = cryptorand.Text()
	_ = cryptorand.Reader
	_, _ = time.LoadLocation("UTC")
	_ = time.Local
	_, _ = filepath.Abs(".")
	_, _ = filepath.EvalSymlinks(".")
	_, _ = filepath.Glob("*")
	_ = filepath.Walk(".", nil)
	_ = filepath.WalkDir(".", nil)
	_, _ = fmt.Print("hello")
	_, _ = fmt.Printf("%s", "hello")
	_, _ = fmt.Println("hello")
	_, _ = fmt.Scan(&input)
	_, _ = fmt.Scanf("%s", &input)
	_, _ = fmt.Scanln(&input)
	print("hello")
	(println)("hello")
}
