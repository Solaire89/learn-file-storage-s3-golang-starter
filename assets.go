package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
)

func (cfg apiConfig) ensureAssetsDir() error {
	if _, err := os.Stat(cfg.assetsRoot); os.IsNotExist(err) {
		return os.Mkdir(cfg.assetsRoot, 0755)
	}
	return nil
}

func getVideoAspectRatio(filepath string) (string, error) {
	type videoParams struct {
		Streams []struct {
			Height int `json:"height"`
			Width  int `json:"width"`
		} `json:"streams"`
	}
	var videoMetadata videoParams
	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-print_format", "json",
		"-show_streams",
		filepath,
	)
	buffPointer := &bytes.Buffer{}
	cmd.Stdout = buffPointer
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("ffprobe error: %v", err)
	}
	if err := json.Unmarshal(buffPointer.Bytes(), &videoMetadata); err != nil {
		return "", fmt.Errorf("error parsing json request: %v", err)
	}
	if len(videoMetadata.Streams) == 0 {
		return "", errors.New("no video streams found")
	}
	var ratioQuotient float64 = 0.0
	var ratio string = ""
	var verticalRatio float64 = 0.5625
	var horizontalRatio float64 = 1.7778

	videoWidth := videoMetadata.Streams[0].Width
	videoHeight := videoMetadata.Streams[0].Height
	ratioQuotient = float64(videoWidth) / float64(videoHeight)
	if math.Abs(ratioQuotient-verticalRatio) <= 0.02 {
		ratio = "9:16"
	} else if math.Abs(ratioQuotient-horizontalRatio) <= 0.02 {
		ratio = "16:9"
	} else {
		ratio = "other"
	}
	return ratio, nil
}
