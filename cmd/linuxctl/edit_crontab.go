package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
)

const crontabTemplate = "crontab://{user}/{view}"
const crontabDescribeUsage = "usage: linuxctl describe crontabs <user> (list accounts with `linuxctl get crontabs --privileged true`)"

func validateCrontabCommand(args []string) error {
	if len(args) < 2 || args[1] != "crontabs" {
		return nil
	}
	switch args[0] {
	case "create":
		return fmt.Errorf("use `linuxctl edit crontabs [user]` or `linuxctl update crontabs [user] --content <text>` to create or replace a crontab")
	case "describe":
		_, positional, _ := splitFlagsAndPositional(args[2:])
		// The original explicit template keyword is also accepted by Resolve.
		if len(positional) > 0 && positional[0] == "crontab" {
			positional = positional[1:]
		}
		if len(positional) == 0 || positional[0] == "" {
			return fmt.Errorf("%s", crontabDescribeUsage)
		}
	}
	return nil
}

// toolText returns the first text of a tools/call result and whether it is an error.
func toolText(r JSONRPCResponse) (string, bool) {
	if r.Error != nil {
		return r.Error.Message, true
	}
	var res struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	json.Unmarshal(r.Result, &res)
	if len(res.Content) == 0 {
		return "", res.IsError
	}
	return res.Content[0].Text, res.IsError
}

// renderRawText prints a tool's text exactly as returned (or its error to
// stderr with a non-zero exit): for a crontab, every byte counts.
func renderRawText(r JSONRPCResponse, reportEmpty bool) {
	text, isErr := toolText(r)
	if isErr {
		fmt.Fprintln(os.Stderr, text)
		os.Exit(1)
	}
	if text == "" && reportEmpty {
		fmt.Fprintln(os.Stderr, "No crontab for the current account.")
	}
	fmt.Print(text)
}

// editCrontab implements `linuxctl edit crontabs [user] [--privileged true]`,
// like `crontab -e`: read the crontab and remember its hash, edit a temporary
// copy in $EDITOR, and write it back only if it changed - refused by the
// daemon if someone changed the crontab in the meantime (if_match).
func editCrontab(authToken string, positional []string, flags map[string]interface{}) error {
	if len(positional) > 1 {
		return fmt.Errorf("usage: linuxctl edit crontabs [user]")
	}
	args := map[string]interface{}{"output_format": "json"}
	if len(positional) > 0 {
		args["user"] = positional[0]
		if v, ok := flags["privileged"]; ok {
			args["privileged"] = v
		}
	}
	call := func() (JSONRPCResponse, error) {
		return tryCallMethod(authToken, nextID(), "tools/call", map[string]interface{}{"name": "cron/manage", "arguments": args}, 0)
	}
	read, err := call()
	if err != nil {
		return err
	}
	text, isErr := toolText(read)
	if isErr {
		return fmt.Errorf("%s", text)
	}
	var cur struct {
		User    string `json:"user"`
		SHA256  string `json:"sha256"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(text), &cur); err != nil {
		return fmt.Errorf("unexpected answer from cron/manage: %w", err)
	}
	hash, err := hex.DecodeString(cur.SHA256)
	if err != nil || len(hash) != sha256.Size || cur.User == "" {
		return fmt.Errorf("cron/manage did not return an account and a valid hash")
	}

	tmp, err := os.CreateTemp("", "crontab-*.txt")
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			os.Remove(tmp.Name())
		}
	}()
	_, writeErr := tmp.WriteString(cur.Content)
	closeErr := tmp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}

	if err := runEditor(tmp.Name()); err != nil {
		return fmt.Errorf("%w (the crontab is unchanged)", err)
	}
	edited, err := os.ReadFile(tmp.Name())
	if err != nil {
		return err
	}
	if string(edited) == cur.Content {
		fmt.Printf("No changes to the crontab of %s.\n", cur.User)
		return nil
	}
	args["content"] = string(edited)
	args["if_match"] = cur.SHA256
	delete(args, "output_format")
	saved, err := call()
	if err != nil {
		keep = true
		return fmt.Errorf("could not confirm the save: %w\nYour edit is kept in %s. Read the crontab again before retrying", err, tmp.Name())
	}
	out, isErr := toolText(saved)
	if isErr {
		keep = true
		return fmt.Errorf("%s\nYour edit is kept in %s. Read the crontab again before retrying", out, tmp.Name())
	}
	fmt.Println(out)
	return nil
}
