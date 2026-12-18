// Package firefox runs JavaScript in Firefox, for tests that compare this module
// with a real browser.
package firefox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const timeout = time.Minute

// page calls the function that the script defines with the input, and sends back
// what it returns.
const page = `<!DOCTYPE html><meta charset="utf-8"><script src="/script.js"></script><script>
(async () => {
	let reply;
	try {
		reply = {output: await run(await (await fetch('/input')).json())};
	} catch (e) {
		reply = {error: String(e)};
	}
	await fetch('/reply', {method: 'POST', body: JSON.stringify(reply)});
})();
</script>`

// Run starts Firefox without a window and with an empty profile, and calls the
// function run that script has to define. It passes input as JSON and stores what
// the function returns in output.
func Run(script string, input, output any) error {
	in, err := json.Marshal(input)
	if err != nil {
		return err
	}

	replies := make(chan []byte, 1)
	serve := func(contentType, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)
			_, _ = io.WriteString(w, body)
		}
	}
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", serve("text/html", page))
	mux.Handle("GET /script.js", serve("text/javascript; charset=utf-8", script))
	mux.Handle("GET /input", serve("application/json", string(in)))
	mux.HandleFunc("POST /reply", func(_ http.ResponseWriter, r *http.Request) {
		if body, err := io.ReadAll(r.Body); err == nil {
			select {
			case replies <- body:
			default:
			}
		}
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	server := &http.Server{Handler: mux, ReadHeaderTimeout: timeout}
	go func() { _ = server.Serve(listener) }()
	defer func() { _ = server.Close() }()

	profile, err := os.MkdirTemp("", "godom-firefox-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(profile) }()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "firefox", "--headless", "--no-remote", "--profile", profile,
		fmt.Sprintf("http://%s/", listener.Addr()))
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) } // so that it can clean up
	cmd.WaitDelay = 10 * time.Second
	if err := cmd.Start(); err != nil {
		return err
	}
	var exitErr error
	exited := make(chan struct{})
	go func() {
		exitErr = cmd.Wait()
		close(exited)
	}()

	var body []byte
	select {
	case body = <-replies:
		cancel()
		<-exited
	case <-exited:
		if ctx.Err() != nil {
			return errors.New("firefox didn't answer in time")
		}
		return fmt.Errorf("firefox exited before it answered: %v", exitErr)
	}

	var reply struct {
		Output json.RawMessage
		Error  string
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return err
	}
	if reply.Error != "" {
		return fmt.Errorf("script failed: %s", reply.Error)
	}
	return json.Unmarshal(reply.Output, output)
}
