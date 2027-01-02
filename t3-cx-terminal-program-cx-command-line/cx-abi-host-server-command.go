package cx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-runtime-value-types-in-memory"
	cxabihostserver "github.com/skycoin/skycoin-cx/t2-cx-operating-system-access-abi-server-for-several-agents"
)

// cxAbiHostServerCommand is the first argument of cx that starts the CX ABI host server.
const cxAbiHostServerCommand = "abi-host-server"

// cxAbiHostServerLibraries are the libraries that CX code in the server may use. The host
// of its environment executes all their commands.
const cxAbiHostServerLibraries = "file,clock,random,cx-host-abi"

// cxAbiHostServerFlags holds the flags of cx abi-host-server.
type cxAbiHostServerFlags struct {
	cxAbiHostServerFlagsAddress      *string
	cxAbiHostServerFlagsAgents       *int
	cxAbiHostServerFlagsEnvironments *int
}

func cxAbiHostServerFlagsDefine(commandLine *flag.FlagSet) cxAbiHostServerFlags {
	return cxAbiHostServerFlags{
		cxAbiHostServerFlagsAddress:      commandLine.String("address", "127.0.0.1:0", "TCP address of this computer to listen on. Port 0 takes a free port."),
		cxAbiHostServerFlagsAgents:       commandLine.Int("agents", 1, "Number of agents that may connect. Each one gets its own key."),
		cxAbiHostServerFlagsEnvironments: commandLine.Int("environments", 4, "Largest number of environments of all agents together."),
	}
}

// commandCxAbiHostServer returns cx abi-host-server, which parses its own arguments with
// cxAbiHostServerFlagsDefine.
func commandCxAbiHostServer() *cobra.Command {
	command := &cobra.Command{
		Use:   cxAbiHostServerCommand + " [flags]",
		Short: "Run the CX code of several agents, each in its own environment",
		Long: `The server runs CX code in environments with their own files in memory, clock
and random numbers. It prints its address and then one key for each agent. An
agent connects over TCP and sends the commands of docs/CxAbiHostServer.md.
Interrupt the server to end it.`,
		DisableFlagParsing:    true,
		DisableFlagsInUseLine: true,
		Run:                   commandExitRun(cxAbiHostServerRun),
	}
	goFlags := flag.NewFlagSet("cx "+cxAbiHostServerCommand, flag.ContinueOnError)
	cxAbiHostServerFlagsDefine(goFlags)
	goFlags.Bool("help", false, "Print this help")
	command.Flags().AddFlagSet(commandFlagsFromGo(goFlags, map[string]string{"help": "h"}))
	return command
}

// cxAbiHostServerRun runs cx abi-host-server with args until the user interrupts it.
func cxAbiHostServerRun(command *cobra.Command, args []string) int {
	commandLine := flag.NewFlagSet("cx "+cxAbiHostServerCommand, flag.ContinueOnError)
	commandLine.SetOutput(os.Stderr)
	flags := cxAbiHostServerFlagsDefine(commandLine)
	commandLine.Usage = func() {}
	if err := commandLine.Parse(args); err != nil {
		if err == flag.ErrHelp {
			commandHelpOf(command)
			return valuetypes.CXSuccess
		}
		commandUsageOf(command)
		return valuetypes.CXCompilationError
	}
	if commandLine.NArg() > 0 || *flags.cxAbiHostServerFlagsAgents < 1 || *flags.cxAbiHostServerFlagsEnvironments < 1 {
		fmt.Fprintf(os.Stderr, "cx %s takes no argument and at least one agent and environment\n", cxAbiHostServerCommand)
		return valuetypes.CXCompilationError
	}
	stop, stopEnd := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopEnd()
	if err := cxAbiHostServerServe(stop, flags, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "cx %s: %v\n", cxAbiHostServerCommand, err)
		return valuetypes.CXRuntimeError
	}
	return valuetypes.CXSuccess
}

// cxAbiHostServerServe prints the address and the keys to stdout and serves until stop is done.
func cxAbiHostServerServe(stop context.Context, flags cxAbiHostServerFlags, stdout io.Writer) error {
	agentKeys := make([]cxabihostserver.CxAbiHostServerAgentKey, *flags.cxAbiHostServerFlagsAgents)
	for index := range agentKeys {
		if _, err := rand.Read(agentKeys[index][:]); err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp", *flags.cxAbiHostServerFlagsAddress)
	if err != nil {
		return err
	}
	lines := listener.Addr().String() + "\n"
	for index := range agentKeys {
		lines += hex.EncodeToString(agentKeys[index][:]) + "\n"
	}
	if _, err := io.WriteString(stdout, lines); err != nil {
		return errors.Join(err, listener.Close())
	}
	return cxabihostserver.CxAbiHostServerStateMakeFof(cxabihostserver.CxAbiHostServerOptions{
		CxAbiHostServerOptionsAgentKeys:             agentKeys,
		CxAbiHostServerOptionsHostStateCountMaximum: *flags.cxAbiHostServerFlagsEnvironments,
		CxAbiHostServerOptionsCxIrRunExecute:        cxAbiHostServerCxIrRunExecute,
	}).CxAbiHostServerStateListenerServeFon(stop, listener)
}

// cxAbiHostServerCxIrRunExecute compiles and runs the CX source of one environment. The run
// calls the host of the environment and reaches nothing else of the computer.
func cxAbiHostServerCxIrRunExecute(input cxabihostserver.CxAbiHostServerCxIrRunInput) int {
	return SourceFilesExecuteFon([]string{"--enable=" + cxAbiHostServerLibraries}, SourceFilesExecuteOptions{
		SourceFilesExecuteOptionsCxIrRunTurnQueue: input.CxAbiHostServerCxIrRunInputTurnQueue,
		SourceFilesExecuteOptionsSourceText:       string(input.CxAbiHostServerCxIrRunInputCxSource),
		SourceFilesExecuteOptionsStdoutWriter:     input.CxAbiHostServerCxIrRunInputPrintedWriter,
		SourceFilesExecuteOptionsStderrWriter:     input.CxAbiHostServerCxIrRunInputPrintedWriter,
		SourceFilesExecuteOptionsStopContext:      input.CxAbiHostServerCxIrRunInputStop,
		SourceFilesExecuteOptionsFileSystem:       input.CxAbiHostServerCxIrRunInputFileSystem,
		SourceFilesExecuteOptionsCxAbiHost:        input.CxAbiHostServerCxIrRunInputHost,
	})
}
