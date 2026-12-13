// Command dialogue samples an authored viseme track on a synthetic character.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/trogonengine/characters"
)

func main() {
	rig := characters.Rig{
		ID: "demo", BindPose: "neutral",
		Slots: []characters.Slot{{ID: "body"}, {ID: "face"}, {ID: "hair", Optional: true}},
	}
	catalog := []characters.Part{
		{ID: "body-a", Slot: "body", Rig: rig.ID, BindPose: rig.BindPose,
			Source: "synthetic/body", Rights: "example metadata only"},
		{ID: "face-a", Slot: "face", Rig: rig.ID, BindPose: rig.BindPose,
			Source: "synthetic/face", Rights: "example metadata only",
			Morphs: []string{"smile", "viseme.aa"}},
	}
	actor, err := characters.Assemble(rig, catalog, characters.Preset{
		ID: "guide", Parts: []string{"face-a", "body-a"}, Weights: map[string]float64{"smile": 0.25},
	})
	if err != nil {
		log.Fatal(err)
	}
	clip, err := actor.Compile([]characters.Track{{
		Morph: "viseme.aa",
		Keys: []characters.Key{
			{At: 0, Value: 0}, {At: 100 * time.Millisecond, Value: 1}, {At: 200 * time.Millisecond, Value: 0},
		},
	}})
	if err != nil {
		log.Fatal(err)
	}
	var pose []characters.Weight
	for _, ms := range []int{0, 50, 100, 200, 50} {
		pose = clip.Sample(time.Duration(ms)*time.Millisecond, pose)
		fmt.Printf("%3d ms", ms)
		for _, w := range pose {
			fmt.Printf("  %s=%.2f", w.Morph, w.Value)
		}
		fmt.Println()
	}
}
