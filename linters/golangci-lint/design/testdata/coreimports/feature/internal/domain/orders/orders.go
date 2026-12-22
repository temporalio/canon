package orders

import (
	cryptorand "crypto/rand"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	clock "time"

	_ "example.org/project/dep"
	_ "example.org/project/feature/internal/domain/values"
	_ "example.org/project/shell" // want `core package example.org/project/feature/internal/domain/orders imports example.org/project/shell, which is outside the core; move domain logic into the core or have the shell pass in the data \(core_imports\)`
)

var (
	_ = clock.Now()    // want `calls time\.Now; pass the value in or inject the dependency \(core_imports\)`
	_ = os.LookupEnv   // References alone do not call the function.
	_ = os.Getenv("X") // want "calls os.Getenv"
	_ = rand.Intn(10)  // want "calls math/rand.Intn"
	_ = url.URL{}
	_ = clock.Unix(0, 0)
	_ = rand.New(rand.NewSource(1)).Intn(10)
)

func ambient() {
	var input string
	_, _ = cryptorand.Int(nil, nil)   // want `calls crypto/rand\.Int; pass the value in or inject the dependency \(core_imports\)`
	_, _ = cryptorand.Prime(nil, 64)  // want `calls crypto/rand\.Prime`
	_, _ = cryptorand.Read(nil)       // want `calls crypto/rand\.Read`
	_ = cryptorand.Text()             // want `calls crypto/rand\.Text`
	_ = cryptorand.Reader             // want `reads crypto/rand\.Reader`
	_, _ = clock.LoadLocation("UTC")  // want `calls time\.LoadLocation`
	_ = clock.Local                   // want `reads time\.Local; pass the value in or inject the dependency \(core_imports\)`
	_, _ = filepath.Abs(".")          // want `calls path/filepath\.Abs`
	_, _ = filepath.EvalSymlinks(".") // want `calls path/filepath\.EvalSymlinks`
	_, _ = filepath.Glob("*")         // want `calls path/filepath\.Glob`
	_ = filepath.Walk(".", nil)       // want `calls path/filepath\.Walk;`
	_ = filepath.WalkDir(".", nil)    // want `calls path/filepath\.WalkDir`
	_, _ = fmt.Print("hello")         // want `calls fmt\.Print;`
	_, _ = fmt.Printf("%s", "hello")  // want `calls fmt\.Printf`
	_, _ = fmt.Println("hello")       // want `calls fmt\.Println`
	_, _ = fmt.Scan(&input)           // want `calls fmt\.Scan;`
	_, _ = fmt.Scanf("%s", &input)    // want `calls fmt\.Scanf`
	_, _ = fmt.Scanln(&input)         // want `calls fmt\.Scanln`
	print("hello")                    // want `calls print;`
	(println)("hello")                // want `calls println;`
}

func explicitInputs() {
	_ = cryptorand.Read
	_ = filepath.Join("a", "b")
	_, _ = filepath.Rel("a", "a/b")
	_ = fmt.Sprintf("%s", "hello")
	_, _ = clock.LoadLocationFromTZData("UTC", nil)
	print := func(string) {}
	print("hello")
}
