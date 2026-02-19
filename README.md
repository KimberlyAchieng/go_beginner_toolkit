# Go Beginner Toolkit – Hello World HTTP Server

## Overview
This project is a simple Go HTTP server that prints **"Hello from Go!"** when you visit it in a browser.  

The goal of this project is to help beginners get started with **Go**, understand how to create a project, run a server, and handle basic HTTP requests.

---

## What is Go?
- Go is a programming language made by Google.  
- It is used to build web servers, cloud services, and tools like Docker.  
- Go is easy to learn, fast, and efficient for backend programming.

---

## Project Requirements
- Windows 10 or 11  
- Visual Studio Code (or any code editor)  
- Go 1.22 or newer  
- Internet browser (to test the server)

---

## How to Set Up the Project

1. **Download & Install Go**  
   Go to [https://go.dev/dl/](https://go.dev/dl/) and download the **Windows installer**.  
   Install it using default settings.

2. **Create Your Project Folder**  
   Example: `C:\Users\YourName\Documents\go-beginner-toolkit`  

3. **Open the Folder in VS Code**  
   Open VS Code → File → Open Folder → select your project folder.

4. **Initialize Go Module**  
   In VS Code terminal, type:

   ```bash
   go mod init go-beginner-toolkit

This creates a file called go.mod which Go uses to manage your project.

Create main.go
Create a file called main.go in the folder and paste this code:

package main

import (
    "fmt"
    "net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from Go!")
}

func main() {
    http.HandleFunc("/", handler)
    fmt.Println("Server running at http://localhost:8080")
    err := http.ListenAndServe(":8080", nil)
    if err != nil {
        fmt.Println("Server failed:", err)
    }
}

How to Run the Project

Open VS Code terminal in the project folder.

Type:

go run main.go


Open your browser and go to:

http://localhost:8080


You should see:

Hello from Go!

How It Works

package main → tells Go this is the main program.

import → loads the packages needed for printing (fmt) and HTTP (net/http).

handler → a function that sends Hello from Go! when someone visits the root URL /.

http.HandleFunc("/", handler) → connects the root URL to the handler.

http.ListenAndServe(":8080", nil) → starts the server on port 8080.

Common Problems & Fixes

Go command not recognized → make sure Go is installed and the bin folder is in your PATH.

Port 8080 already in use → change the port number in main.go to something like 8081.

go.mod missing module declaration → delete it and run go mod init go-beginner-toolkit again.

References & Learning Resources

Official Go Documentation

Go by Example – HTTP Servers

StackOverflow – Go HTTP Questions

Final Note

This project is meant for beginners. It’s simple but teaches you how to:

Set up a Go project

Create an HTTP server

Handle basic routes

Test your project in a browser