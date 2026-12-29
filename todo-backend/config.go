package main

import (
	"log"
	"os"
	"strconv"
)

// mustEnv returns a required env variable. There are no defaults in the code
// (exercise 2.6): the values come from the manifests, or the Makefile locally.
func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("env variable %s is not set", key)
	}
	return v
}

// mustPositiveInt returns a required env variable holding a number above zero.
func mustPositiveInt(key string) int {
	n, err := strconv.Atoi(mustEnv(key))
	if err != nil || n < 1 {
		log.Fatalf("env variable %s must be a positive integer", key)
	}
	return n
}
