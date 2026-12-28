package main

import (
	"context"
	"embed"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

//go:embed scripts/reset-lab.sh
var reset_script embed.FS

//go:embed scripts/get-creds.sh
var cred_script embed.FS

var FAIL_MSG = "FAIL"

func main() {

	var err_arr []error

	// serial tasks
	err := reset_lab()
	if err != nil {
		fmt.Printf("Bad reset\n")
		return
	}
	credentials, err := get_credentials()
	if err != nil {
		fmt.Printf("Got no credentials")
		return
	}
	create_client()

	//setup for parallelization
	var lock sync.Mutex

	// parallel tasks
	var waitgrp sync.WaitGroup
	waitgrp.Add(1)
	go start_client_writer(&waitgrp, &lock, &err_arr, credentials)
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
	delete_args := strings.Fields(
		"delete pod pgclient -n demo")
	timeout := 1000 * time.Second
	out, err := run(timeout, "kubectl", args...)

	if out == "" || len(out) == 0 {
		fmt.Println("Ah fuck, no out\n")
	} else if strings.Contains(out, "AlreadyExists") {
		out, err = run(timeout, "kubectl", delete_args...)
		if err != nil {
			// catch the intermediate failure
			return err
		}
		if !strings.Contains(out, "deleted") {
			bad_result := fmt.Sprintf("Didn't delete pod correctly, something weird happend:\n%s",
				out)
			return errors.New(bad_result)
		}
		// now redo the original
		out, err = run(timeout, "kubectl", args...)
	} else {
		fmt.Printf("Some output:\n%s\n", out)
	}
	if err != nil {
		fmt.Println("Had an error\n")
		return err
	}
	return nil
}

// stop the write process
// func stop_client_writer() error {
// }

// start the write process
func start_client_writer(waitcxt *sync.WaitGroup, lock *sync.Mutex, err_arr *[]error,
	credentials map[string]any) error {

	defer waitcxt.Done()
	args := []string{}
}

// this runs the reset-lab.sh script in scripts/, this is going to destroy all the postgresql pods
// and then bring them back up, then get the credentials from the data-integrator
func reset_lab() error {
	s_reset_script, err := reset_script.ReadFile("scripts/reset-lab.sh")
	if err != nil {
		return errors.New("No credentials found!\n")
	}
	timeout := 1000 * time.Second
	// credential_string_json, err := run(timeout, "bash", "-c", string(s_reset_script))
	_, err = run(timeout, "bash", "-c", string(s_reset_script))
	if err != nil {
		return errors.New("Running reset failed!\n")
	}

	return nil
}

func get_credentials() (map[string]any, error) {
	var ret map[string]any
	b_cred_script, err := cred_script.ReadFile("scripts/get-creds.sh")
	if err != nil {
		return ret, errors.New("No credentials found!\n")
	}
	timeout := 1000 * time.Second
	// credential_string_json, err := run(timeout, "bash", "-c", string(s_reset_script))
	out, err := run(timeout, "bash", "-c", string(b_cred_script))
	if err != nil {
		return ret, errors.New("Running reset failed!\n")
	}

	err = json.Unmarshal([]byte(out), &ret)
	ret, ok := ret["data-integrator/0"].(map[string]any)["results"].(map[string]any)["postgresql"].(map[string]any)
	if !ok {
		return ret, errors.New("Something wrong with credential result, not expected type")
	}
	return ret, nil
}
