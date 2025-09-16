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
}
EOF

# Stage & commit
git add .
git commit -s -m "JIRA-123: Add initial hello world program"

# Push to main (normal push)
git push origin main
