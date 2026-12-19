package rp

import (
	"maps"
	"slices"
)

// NoChannel means no RP mix: not identified, or no per-room override ("Automatic").
const NoChannel = -1

var channels = map[int]string{
	0:   "Main Mix",
	1:   "Mellow Mix",
	2:   "RockIt!",
	3:   "The Globe",
	5:   "Beyond",
	42:  "Serenity",
	945: "KFAT",
}

// ChannelName looks up a supported Radio Paradise mix by channel ID.
func ChannelName(id int) (string, bool) {
	name, ok := channels[id]
	return name, ok
}

type Mix struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Mixes lists the automatic choice first, followed by supported channel IDs.
func Mixes() []Mix {
	mixes := []Mix{{ID: NoChannel, Name: "Automatic"}}
	for _, id := range slices.Sorted(maps.Keys(channels)) {
		mixes = append(mixes, Mix{ID: id, Name: channels[id]})
	}
	return mixes
}
