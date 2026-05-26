// main.go
// ============================================================
// HOW HTTP WORKS: from reading a file to serving over the network
//
// We go layer by layer:
//   1. Reading/Writing bytes from a file  (os + bufio)
//   2. Raw TCP server                     (net.Conn)
//   3. Manual HTTP over TCP               (parsing by hand)
//   4. Proper HTTP with net/http          (the stdlib abstraction)
//
// Run each section by changing the call inside main().
// ============================================================

package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// ============================================================
// LAYER 1: Reading and Writing bytes — the foundation of everything
//
// Before HTTP, before TCP, everything is just bytes being read
// and written. A file, a socket, a buffer — all implement the
// same two interfaces:
//
//   io.Reader: Read(p []byte) (n int, err error)
//   io.Writer: Write(p []byte) (n int, err error)
//
// This is Go's core insight: a file, a TCP connection, an HTTP
// body — they are ALL the same thing at this level.
// ============================================================

func layer1_fileReadWrite() {
	fmt.Println("=== LAYER 1: File I/O (raw bytes) ===")

	// --- WRITE: create a file and write bytes into it ---
	// os.Create returns a *os.File which implements io.Writer
	file, err := os.Create("/tmp/demo.txt")
	if err != nil {
		panic(err)
	}

	// Write() sends bytes into the file's internal buffer,
	// which the OS eventually flushes to disk.
	// This is EXACTLY the same model as w.Write() in an HTTP handler.
	file.Write([]byte("GET /hello HTTP/1.1\r\n"))
	file.Write([]byte("Host: localhost\r\n"))
	file.Write([]byte("\r\n")) // blank line = end of headers (HTTP uses this too)
	file.Write([]byte("body content here"))
	file.Close()

	fmt.Println("wrote to file — bytes sitting on disk")

	// --- READ: open the file and read bytes from it ---
	// os.Open returns a *os.File which implements io.Reader
	f, _ := os.Open("/tmp/demo.txt")
	defer f.Close()

	// bufio.Reader wraps any io.Reader and adds buffering.
	// Instead of one syscall per byte, it reads a chunk at a time.
	// Go's HTTP server wraps the TCP socket in exactly this way.
	reader := bufio.NewReader(f)

	fmt.Println("\nbyte-by-byte read from file:")
	for {
		// ReadString reads until it hits the delimiter '\n'
		// This is exactly how Go reads HTTP request lines from the socket
		line, err := reader.ReadString('\n')
		fmt.Printf("  line: %q\n", line)
		if err == io.EOF {
			break
		}
	}

	// Key insight:
	// os.File, net.Conn, http.Request.Body — all io.Reader
	// os.File, net.Conn, http.ResponseWriter — all io.Writer
	// The abstraction is the same. Only the destination changes.
	fmt.Println("\nKey: file I/O and network I/O use the same interface.")
}

// ============================================================
// LAYER 2: Raw TCP server
//
// TCP gives us a reliable byte stream between two machines.
// It handles: packet ordering, retransmission, flow control.
// It knows NOTHING about HTTP — it just moves bytes.
//
// A TCP connection is a net.Conn, which is:
//   - an io.Reader  (read bytes the client sent)
//   - an io.Writer  (write bytes back to the client)
//
// Sound familiar? Same as the file above.
// ============================================================

func layer2_rawTCP() {
	fmt.Println("=== LAYER 2: Raw TCP server ===")
	fmt.Println("listening on :8081 — open another terminal and run:")
	fmt.Println("  nc localhost 8081")
	fmt.Println("  (type anything and press enter)")

	ln, err := net.Listen("tcp", ":8081")
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	// Accept blocks until a client connects.
	// Returns a net.Conn — the bidirectional channel we discussed.
	conn, err := ln.Accept()
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	fmt.Println("client connected!")

	// conn is BOTH reader and writer on the same socket.
	// This is the single canal we talked about.

	// READ from the socket — bytes the client sent
	buf := make([]byte, 1024)
	n, _ := conn.Read(buf)
	received := string(buf[:n])
	fmt.Printf("received %d bytes: %q\n", n, received)

	// WRITE back — bytes go into the TCP send buffer,
	// the OS flushes them as packets to the client.
	response := fmt.Sprintf("you sent: %q\n", received)
	conn.Write([]byte(response))

	// At this level there is no concept of "request" or "response".
	// Just bytes flowing in both directions on the same conn.
	fmt.Println("TCP: done. No HTTP, no headers, just raw bytes.")
}

// ============================================================
// LAYER 3: HTTP by hand — parsing the protocol manually
//
// HTTP/1.1 is just a text convention on top of TCP:
//
//   REQUEST format:
//     METHOD /path HTTP/1.1\r\n
//     Header-Name: value\r\n
//     \r\n                      ← blank line marks end of headers
//     body bytes...
//
//   RESPONSE format:
//     HTTP/1.1 STATUS_CODE reason\r\n
//     Header-Name: value\r\n
//     \r\n
//     body bytes...
//
// That's it. HTTP is just a agreed-upon way to format the bytes
// flowing through the TCP connection.
// ============================================================

func layer3_manualHTTP() {
	fmt.Println("=== LAYER 3: Manual HTTP over raw TCP ===")
	fmt.Println("listening on :8082 — open browser at http://localhost:8082")

	ln, _ := net.Listen("tcp", ":8082")
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}

		// Each connection is handled concurrently — like Go's HTTP server does.
		go handleManualHTTP(conn)
	}
}

func handleManualHTTP(conn net.Conn) {
	defer conn.Close()

	// Wrap the raw conn in a bufio.Reader.
	// This is EXACTLY what net/http does internally.
	reader := bufio.NewReader(conn)

	// --- Parse the request line ---
	// "GET /hello HTTP/1.1\r\n"
	requestLine, err := reader.ReadString('\n')
	if err != nil {
		return
	}
	requestLine = strings.TrimSpace(requestLine)
	parts := strings.Split(requestLine, " ")
	if len(parts) < 3 {
		return
	}
	method := parts[0] // "GET"
	path := parts[1]   // "/hello"
	proto := parts[2]  // "HTTP/1.1"

	fmt.Printf("parsed: method=%s path=%s proto=%s\n", method, path, proto)

	// --- Parse headers ---
	// Read lines until we hit the blank line "\r\n"
	headers := map[string]string{}
	for {
		line, err := reader.ReadString('\n')
		if err != nil || line == "\r\n" {
			break // blank line = end of headers
		}
		line = strings.TrimSpace(line)
		if idx := strings.Index(line, ": "); idx != -1 {
			key := line[:idx]
			val := line[idx+2:]
			headers[key] = val
		}
	}
	fmt.Printf("headers: %v\n", headers)

	// At this point the body (if any) is still sitting in reader,
	// waiting to be consumed — exactly like r.Body in a real handler.

	// --- Build the response manually ---
	body := fmt.Sprintf(
		`<h1>Manual HTTP</h1><p>You hit: %s %s</p><p>Time: %s</p>`,
		method, path, time.Now().Format(time.RFC3339),
	)

	// Write the status line + headers + blank line + body
	// This is what w.WriteHeader() and w.Write() do under the hood.
	response := strings.Join([]string{
		"HTTP/1.1 200 OK",
		"Content-Type: text/html",
		fmt.Sprintf("Content-Length: %d", len(body)),
		"Connection: close",
		"",   // blank line — marks end of headers
		body, // body starts here
	}, "\r\n")

	// Write the entire response as bytes into the TCP connection.
	// The OS buffers this and sends as TCP packets.
	conn.Write([]byte(response))

	fmt.Println("sent manual HTTP response")
}

// ============================================================
// LAYER 4: net/http — the full abstraction
//
// net/http does exactly what we did in layer 3, but:
//   - handles edge cases (chunked encoding, keep-alive, TLS...)
//   - gives you http.Request instead of manual parsing
//   - gives you http.ResponseWriter instead of conn.Write()
//   - manages a goroutine pool for concurrent connections
//
// The key realization:
//   r *http.Request     = the parsed bufio.Reader over the socket
//   w http.ResponseWriter = the bufio.Writer over the same socket
//
// Same socket. Same bytes. Just abstracted.
// ============================================================

func layer4_properHTTP() {
	fmt.Println("=== LAYER 4: net/http (full abstraction) ===")
	fmt.Println("listening on :8083")
	fmt.Println("  GET  http://localhost:8083/hello")
	fmt.Println("  POST http://localhost:8083/echo  (with any body)")

	mux := http.NewServeMux()

	// --- Handler that shows what Go received ---
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		// r.Body is the bufio.Reader over the TCP socket.
		// It has NOT been read yet — body is still in the buffer.
		body, _ := io.ReadAll(r.Body) // now we drain it
		defer r.Body.Close()

		fmt.Printf("[/hello] method=%s headers=%v body=%q\n",
			r.Method, r.Header, string(body))

		// w is the bufio.Writer over the same TCP socket.
		// These writes go into RAM first (the buffer).
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`{"message":"hello from layer 4"}`))

		// When this handler returns, Go flushes w's buffer → TCP packets → client.
	})

	// --- Handler that streams a response chunk by chunk ---
	// This is where Flush() becomes visible.
	mux.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", 500)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("X-Content-Type-Options", "nosniff")

		for i := 1; i <= 5; i++ {
			// Write goes to the in-process buffer.
			fmt.Fprintf(w, "chunk %d\n", i)

			// Flush forces the buffer to drain into the TCP socket NOW.
			// Without this, the client would receive everything at once at the end.
			flusher.Flush()

			fmt.Printf("[/stream] flushed chunk %d\n", i)
			time.Sleep(500 * time.Millisecond)
		}
	})

	// --- Handler that echoes the request body ---
	mux.HandleFunc("/echo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}

		// r.Body is an io.ReadCloser — same interface as a file.
		// The bytes are in the in-process buffer, waiting.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read error", 500)
			return
		}
		defer r.Body.Close()

		fmt.Printf("[/echo] received %d bytes\n", len(body))

		// Write the echoed body back — goes to w's buffer,
		// flushed to TCP when handler returns.
		w.Header().Set("Content-Type", "text/plain")
		w.Write(body)
	})

	// --- The server itself ---
	// net.Listen("tcp", ":8083")  ← this happens inside
	// for each connection → goroutine → bufio.Reader + bufio.Writer → your handler
	server := &http.Server{
		Addr:    ":8083",
		Handler: mux,

		// These timeouts exist because the TCP connection stays open (Keep-Alive).
		// Without them a slow client could hold the connection forever.
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second, // keep-alive idle time
	}

	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}

// ============================================================
// SUMMARY: The full picture
//
//  Client sends request
//       │
//       ▼
//  TCP packets arrive at kernel
//  OS puts bytes in socket's receive buffer
//       │
//       ▼
//  net.Conn.Read() — Go reads from OS buffer into process RAM
//  bufio.Reader wraps it — reads in chunks, not byte-by-byte
//       │
//       ▼
//  net/http parses the bytes:
//    - request line  → r.Method, r.URL
//    - headers       → r.Header
//    - body          → r.Body (still a Reader, not yet consumed)
//       │
//       ▼
//  YOUR HANDLER runs
//    - r *http.Request     → read side  (bufio.Reader over socket)
//    - w http.ResponseWriter → write side (bufio.Writer over socket)
//    - SAME socket, two views, one canal
//       │
//       ▼
//  Handler returns → Go flushes w's buffer
//  Bytes go to OS send buffer → TCP packets → client
//
//  For HTTPS: tls.Conn sits between bufio and net.Conn.
//  Encrypt/decrypt is transparent. Your handler is identical.
// ============================================================

func main() {
	// Uncomment the layer you want to run:

	layer1_fileReadWrite()
	// layer2_rawTCP()
	// layer3_manualHTTP()
	// layer4_properHTTP()
}
