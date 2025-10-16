package main

import (
	"flag"
	"io"
	"log"
	"os"
	"os/exec"

	"github.com/creack/pty"
	"go.bug.st/serial"
)

func main() {
	// Find the "--" separator to distinguish serial args from the command
	args := os.Args[1:]
	separatorIndex := -1
	for i, arg := range args {
		if arg == "--" {
			separatorIndex = i
			break
		}
	}

	var serialArgs []string
	var commandAndArgs []string

	if separatorIndex != -1 {
		serialArgs = args[:separatorIndex]
		commandAndArgs = args[separatorIndex+1:]
	} else {
		serialArgs = args
	}

	// Define and parse serial port flags from the serialArgs
	fs := flag.NewFlagSet("serial", flag.ExitOnError)
	baudRate := fs.Int("baud", 115200, "Baud rate")
	dataBits := fs.Int("databits", 8, "Data bits (5, 6, 7, 8)")
	parity := fs.String("parity", "N", "Parity (N, O, E, M, S)")
	stopBits := fs.String("stopbits", "1", "Stop bits (1, 1.5, 2)")

	// We need to find the port name, which is the first non-flag argument
	var portName string
	fs.Parse(serialArgs)
	nonFlagArgs := fs.Args()
	if len(nonFlagArgs) > 0 {
		portName = nonFlagArgs[0]
	} else {
		log.Fatal("Error: Serial port path is required.")
	}

	// Convert parity and stop bits from string to serial package constants
	var parityMode serial.Parity
	switch *parity {
	case "N":
		parityMode = serial.NoParity
	case "O":
		parityMode = serial.OddParity
	case "E":
		parityMode = serial.EvenParity
	case "M":
		parityMode = serial.MarkParity
	case "S":
		parityMode = serial.SpaceParity
	default:
		log.Fatalf("Invalid parity setting: %s", *parity)
	}

	var stopBitsMode serial.StopBits
	switch *stopBits {
	case "1":
		stopBitsMode = serial.OneStopBit
	case "1.5":
		stopBitsMode = serial.OnePointFiveStopBits
	case "2":
		stopBitsMode = serial.TwoStopBits
	default:
		log.Fatalf("Invalid stop bits setting: %s", *stopBits)
	}

	// Open serial port
	mode := &serial.Mode{
		BaudRate: *baudRate,
		DataBits: *dataBits,
		Parity:   parityMode,
		StopBits: stopBitsMode,
	}
	port, err := serial.Open(portName, mode)
	if err != nil {
		log.Fatalf("Error opening serial port %s: %v", portName, err)
	}
	defer port.Close()

	// Determine the command to execute
	if len(commandAndArgs) == 0 {
		log.Fatal("Error: A command to execute is required after '--'.")
	}
	cmd := exec.Command(commandAndArgs[0], commandAndArgs[1:]...)

	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	// Start the command with a PTY
	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Fatalf("Error starting command: %v", err)
	}
	defer ptmx.Close()

	// Bidirectional copy
	go func() { _, _ = io.Copy(ptmx, port) }()
	go func() { _, _ = io.Copy(port, ptmx) }()

	// Wait for the command to exit
	if err := cmd.Wait(); err != nil {
		log.Printf("Command finished with error: %v", err)
	}
}
