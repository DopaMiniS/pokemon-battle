//go:build !windows

package main

import "fmt"

func notice(s string)              { fmt.Println(s) }
func launch(dir, url string) error { return fmt.Errorf("Windows only") }
