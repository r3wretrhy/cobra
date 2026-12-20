package cobra

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompleteRequiredFlagsIgnoresFalseAnnotation(t *testing.T) {
	rootCmd := &Command{
		Use: "root",
		Run: emptyRun,
	}
	rootCmd.Flags().String("req", "", "required flag")
	rootCmd.Flags().String("opt", "", "optional flag")
	if err := rootCmd.Flags().SetAnnotation("req", BashCompOneRequiredFlag, []string{"false"}); err != nil {
		t.Fatalf("SetAnnotation failed: %v", err)
	}

	output, err := executeCommand(rootCmd, ShellCompNoDescRequestCmd, "-")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Because req is annotated as "false", it should not suppress other flags.
	expected := strings.Join([]string{
		"--help",
		"-h",
		"--opt",
		"--req",
		":4",
		"Completion ended with directive: ShellCompDirectiveNoFileComp", ""}, "\n")

	if output != expected {
		t.Errorf("expected: %q, got: %q", expected, output)
	}

	// Also verify bash v1 completion script does not add --req to must_have_one_flag.
	buf := new(bytes.Buffer)
	if err := rootCmd.GenBashCompletion(buf); err != nil {
		t.Fatalf("GenBashCompletion failed: %v", err)
	}
	if strings.Contains(buf.String(), "must_have_one_flag+=(\"--req=") {
		t.Errorf("GenBashCompletion unexpectedly marked --req as required when annotation is false")
	}
}
