# Clone your new repo
git clone https://github.com/ravithejbhandary/go-git-test.git
cd go-git-test

# Create a simple Go program
mkdir hello && cd hello
cat > main.go <<EOF
package main

import "fmt"

func main() {
    fmt.Println("Hello, Git workflow test!")
	fmt.Println("This is a modification for testing squash commits.")
}

