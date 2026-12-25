//go:build !linux

package main

import "context"

func trayHostAvailable(context.Context) bool { return true }
