package main

import (
	"bytes"
	"fmt"
	"os/exec"
)

func processVideoForFastStart(filepath string) (string, error) {
	outPutFile := fmt.Sprintf("%s.processing", filepath)
	cmd := exec.Command(
		"ffmpeg",
		"-i", filepath,
		"-c", "copy",
		"-movflags",
		"faststart",
		"-f", "mp4",
		outPutFile,
	)
	var stdOut bytes.Buffer
	var stdErr bytes.Buffer
	cmd.Stdout = &stdOut
	cmd.Stderr = &stdErr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("error running command: %v", stdErr.String())
	}

	return outPutFile, nil
}
