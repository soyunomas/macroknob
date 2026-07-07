package protocol

import "fmt"

type MediaCode string

const (
	MediaVolumeDown MediaCode = "volume_down"
	MediaVolumeUp   MediaCode = "volume_up"
	MediaMute       MediaCode = "mute"
	MediaPlayPause  MediaCode = "play_pause"
	MediaNext       MediaCode = "next"
	MediaPrevious   MediaCode = "previous"
	MediaStop       MediaCode = "stop"
)

var mediaCodes = map[MediaCode]uint16{
	MediaVolumeDown: 0x00EA,
	MediaVolumeUp:   0x00E9,
	MediaMute:       0x00E2,
	MediaPlayPause:  0x00CD,
	MediaNext:       0x00B5,
	MediaPrevious:   0x00B6,
	MediaStop:       0x00B7,
}

var mediaAliases = map[string]MediaCode{
	"volume_down": MediaVolumeDown,
	"volumedown":  MediaVolumeDown,
	"vol-down":    MediaVolumeDown,
	"volume_up":   MediaVolumeUp,
	"volumeup":    MediaVolumeUp,
	"vol-up":      MediaVolumeUp,
	"mute":        MediaMute,
	"play_pause":  MediaPlayPause,
	"playpause":   MediaPlayPause,
	"next":        MediaNext,
	"previous":    MediaPrevious,
	"prev":        MediaPrevious,
	"stop":        MediaStop,
}

func ConsumerCode(code MediaCode) (uint16, error) {
	consumer, ok := mediaCodes[code]
	if !ok {
		return 0, fmt.Errorf("codigo media desconocido %q", code)
	}
	return consumer, nil
}

func ParseMediaCode(s string) (MediaCode, error) {
	code, ok := mediaAliases[lower(s)]
	if !ok {
		return "", fmt.Errorf("codigo media desconocido %q", s)
	}
	return code, nil
}

func AllMediaCodes() []MediaCode {
	return []MediaCode{
		MediaVolumeDown,
		MediaVolumeUp,
		MediaMute,
		MediaPlayPause,
		MediaNext,
		MediaPrevious,
		MediaStop,
	}
}
