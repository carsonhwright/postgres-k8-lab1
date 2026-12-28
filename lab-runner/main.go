package main

import (
	"context"
	"embed"
	_ "embed"
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"time"
)

//go:embed scripts/reset-lab.sh
var reset_script embed.FS
var FAIL_MSG = "FAIL"

func main() {

	var err_arr []error

	// serial tasks
	creds, err := get_credentials(reset_script)
	if err != nil {
		fmt.Printf("Got no credentials, oof!")
	}
	create_client()

	//setup for parallelization
	var lock sync.Mutex

	// parallel tasks
	var waitgrp sync.WaitGroup
	waitgrp.Add(1)
	go start_client_writer(&waitgrp, &lock, &err_arr, creds)
	waitgrp.Wait()
	// TODO probably not going to use this
	// waitgrp.Go(start_client_writer())
}

func run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

// Tell create a client, no need for parallelization
func create_client() error {
	args := []string{
		"run", "pgclient", "-n",
		"demo", "--image=postgres:16", "--restart=Never",
		"--", "sleep", "infinity"}

	out, err := run(1000, "kubectl", args...)
	if out == "" || len(out) == 0 {
		fmt.Println("Ah fuck, no out")
	} else {
		fmt.Printf("Some output:\n%s\n", out)
	}
	if err != nil {
		fmt.Println("Had an error")
		return err
	}
	return nil
}

// stop the write process
func stop_client_writer() error {
}

// start the write process
func start_client_writer(waitcxt *sync.WaitGroup, lock *sync.Mutex, err_arr *[]error,
	credentials []string) error {

	defer waitcxt.Done()
	args := []string{}
}

func get_credentials(get_cred_script embed.FS) ([]string, error) {
	var ret []string
	// dir, err := os.Getwd()
	// fp := filepath.Join(dir, "scripts", "reset-lab.sh")
	s_reset_script, err := reset_script.ReadFile("reset-lab.sh")
	if err != nil {
		return ret, errors.New("No credentials found!")
	}
	timeout := 1000 * time.Second
	credential_string_json, err := run(timeout, "bash", "-c", string(s_reset_script))
	if err != nil {
		return ret, errors.New("Running reset failed!")
	}

	//TODO breakpoint here
	credential_string_json

	return ret, nil
}
