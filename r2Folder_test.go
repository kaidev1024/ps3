package ps3

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"testing"
)

// Each R2 folder enum declares its members four times over: the iota const
// block, All*, the IsValid switch, and the toString/fromString maps. Those
// lists are hand-maintained and nothing makes them agree, so the tests
// below exist to catch drift between them. Drift is not loud: a folder
// missing from toString falls through to String()'s strconv.Itoa, and the
// object silently lands under a numeric key like "4/pageID/imageID.webp"
// instead of its folder.
//
// Constrained to ~uint8 (what all three enums are) so the helper can check
// that All* is contiguous from 0 and matches the const block's iota order.
type r2Folder interface{ ~uint8 }

// r2FolderCase bundles one enum's declarations with the method expressions
// needed to exercise it, since methods can't be reached through a type
// parameter.
type r2FolderCase[T r2Folder] struct {
	name       string
	all        []T
	toString   map[T]string
	fromString map[string]T
	isValid    func(T) bool
	str        func(T) string
	unmarshal  func(*T, any) error
	marshal    func(T, io.Writer)
	// invalid is a value outside the const block, used to pin the
	// behavior of the unhappy paths.
	invalid T
}

func runR2FolderTest[T r2Folder](t *testing.T, c r2FolderCase[T]) {
	t.Helper()

	t.Run(c.name+" declarations agree", func(t *testing.T) {
		if len(c.toString) != len(c.all) {
			t.Errorf("%s: All has %d members but toString has %d", c.name, len(c.all), len(c.toString))
		}
		if len(c.fromString) != len(c.all) {
			t.Errorf("%s: All has %d members but fromString has %d", c.name, len(c.all), len(c.fromString))
		}
	})

	t.Run(c.name+" All is the const block in iota order", func(t *testing.T) {
		// Guards against a member being appended to the const block but
		// not to All, and against All being reordered: the numeric values
		// are what UnmarshalGQL accepts as json.Number, so reordering
		// them silently remaps stored values.
		for i, member := range c.all {
			if uint8(member) != uint8(i) {
				t.Errorf("%s: All[%d] = %d, want %d", c.name, i, uint8(member), i)
			}
		}
	})

	t.Run(c.name+" every member round-trips", func(t *testing.T) {
		for _, member := range c.all {
			if !c.isValid(member) {
				t.Errorf("%s(%d): IsValid() = false, want true", c.name, uint8(member))
			}

			name := c.str(member)
			if want := c.toString[member]; name != want {
				t.Errorf("%s(%d): String() = %q, want %q", c.name, uint8(member), name, want)
			}
			if name == "" {
				t.Errorf("%s(%d): String() is empty", c.name, uint8(member))
				continue
			}
			// String() falls back to strconv.Itoa for members missing
			// from toString, so a numeric name means the maps have
			// drifted from the const block. The name becomes a path
			// segment in an R2 key, so this must never happen.
			if _, err := strconv.Atoi(name); err == nil {
				t.Errorf("%s(%d): String() = %q, which is numeric - member is missing from toString", c.name, uint8(member), name)
			}
			if strings.ContainsAny(name, "/ ") {
				t.Errorf("%s(%d): String() = %q contains a path separator or space", c.name, uint8(member), name)
			}

			var parsed T
			if err := c.unmarshal(&parsed, name); err != nil {
				t.Errorf("%s: UnmarshalGQL(%q): unexpected error: %v", c.name, name, err)
			} else if parsed != member {
				t.Errorf("%s: UnmarshalGQL(%q) = %d, want %d", c.name, name, uint8(parsed), uint8(member))
			}
		}
	})

	t.Run(c.name+" toString and fromString are inverses", func(t *testing.T) {
		for member, name := range c.toString {
			back, ok := c.fromString[name]
			if !ok {
				t.Errorf("%s: %q is in toString but not fromString", c.name, name)
				continue
			}
			if back != member {
				t.Errorf("%s: fromString[%q] = %d, want %d", c.name, name, uint8(back), uint8(member))
			}
		}
		for name, member := range c.fromString {
			back, ok := c.toString[member]
			if !ok {
				t.Errorf("%s: %d is in fromString but not toString", c.name, uint8(member))
				continue
			}
			if back != name {
				t.Errorf("%s: toString[%d] = %q, want %q", c.name, uint8(member), back, name)
			}
		}
	})

	t.Run(c.name+" names are unique", func(t *testing.T) {
		seen := make(map[string]T, len(c.all))
		for _, member := range c.all {
			name := c.str(member)
			if prior, ok := seen[name]; ok {
				t.Errorf("%s: %d and %d both stringify to %q", c.name, uint8(prior), uint8(member), name)
			}
			seen[name] = member
		}
	})

	t.Run(c.name+" accepts numeric input", func(t *testing.T) {
		// gqlgen hands over json.Number when a client sends the enum as a
		// number rather than a string.
		for _, member := range c.all {
			var parsed T
			if err := c.unmarshal(&parsed, json.Number(strconv.Itoa(int(member)))); err != nil {
				t.Errorf("%s: UnmarshalGQL(json.Number(%d)): unexpected error: %v", c.name, uint8(member), err)
				continue
			}
			if parsed != member {
				t.Errorf("%s: UnmarshalGQL(json.Number(%d)) = %d", c.name, uint8(member), uint8(parsed))
			}
		}
	})

	t.Run(c.name+" rejects bad input", func(t *testing.T) {
		cases := []struct {
			name  string
			input any
		}{
			{"unknown string", "definitely-not-a-folder"},
			{"empty string", ""},
			{"uppercased name", strings.ToUpper(c.str(c.all[0]))},
			{"out-of-range number", json.Number(strconv.Itoa(int(c.invalid)))},
			{"non-integer number", json.Number("1.5")},
			{"wrong type", true},
			{"nil", nil},
		}
		for _, tc := range cases {
			var parsed T
			if err := c.unmarshal(&parsed, tc.input); err == nil {
				t.Errorf("%s: UnmarshalGQL(%v as %s): expected an error, got %d", c.name, tc.input, tc.name, uint8(parsed))
			}
		}
	})

	t.Run(c.name+" marshals as a quoted name", func(t *testing.T) {
		for _, member := range c.all {
			var sb strings.Builder
			c.marshal(member, &sb)
			if want := strconv.Quote(c.str(member)); sb.String() != want {
				t.Errorf("%s: MarshalGQL() = %s, want %s", c.name, sb.String(), want)
			}
		}
	})

	t.Run(c.name+" out-of-range member is invalid", func(t *testing.T) {
		if c.isValid(c.invalid) {
			t.Errorf("%s(%d): IsValid() = true, want false", c.name, uint8(c.invalid))
		}
		// Documents the String() fallback that the drift checks above
		// rely on: an unmapped member stringifies to its number.
		if got, want := c.str(c.invalid), strconv.Itoa(int(c.invalid)); got != want {
			t.Errorf("%s(%d): String() = %q, want %q", c.name, uint8(c.invalid), got, want)
		}
	})
}

func TestAvatarR2Folder(t *testing.T) {
	runR2FolderTest(t, r2FolderCase[AvatarR2Folder]{
		name:       "AvatarR2Folder",
		all:        AllAvatarR2Folder,
		toString:   avatarR2FolderToString,
		fromString: avatarR2FolderFromString,
		isValid:    AvatarR2Folder.IsValid,
		str:        AvatarR2Folder.String,
		unmarshal:  (*AvatarR2Folder).UnmarshalGQL,
		marshal:    AvatarR2Folder.MarshalGQL,
		invalid:    AvatarR2Folder(99),
	})
}

func TestPageR2Folder(t *testing.T) {
	runR2FolderTest(t, r2FolderCase[PageR2Folder]{
		name:       "PageR2Folder",
		all:        AllPageR2Folder,
		toString:   pageR2FolderToString,
		fromString: pageR2FolderFromString,
		isValid:    PageR2Folder.IsValid,
		str:        PageR2Folder.String,
		unmarshal:  (*PageR2Folder).UnmarshalGQL,
		marshal:    PageR2Folder.MarshalGQL,
		invalid:    PageR2Folder(99),
	})
}

func TestSubjectR2Folder(t *testing.T) {
	runR2FolderTest(t, r2FolderCase[SubjectR2Folder]{
		name:       "SubjectR2Folder",
		all:        AllSubjectR2Folder,
		toString:   subjectR2FolderToString,
		fromString: subjectR2FolderFromString,
		isValid:    SubjectR2Folder.IsValid,
		str:        SubjectR2Folder.String,
		unmarshal:  (*SubjectR2Folder).UnmarshalGQL,
		marshal:    SubjectR2Folder.MarshalGQL,
		invalid:    SubjectR2Folder(99),
	})
}

// TestR2FolderNames pins the folder names themselves. They are path
// segments in R2 keys, so renaming one orphans every object already
// written under the old name - these assertions are here to make that
// rename deliberate rather than incidental.
func TestR2FolderNames(t *testing.T) {
	t.Run("avatar", func(t *testing.T) {
		want := map[AvatarR2Folder]string{
			AvatarR2FolderCollection:  "collection",
			AvatarR2FolderGame:        "game",
			AvatarR2FolderUser:        "user",
			AvatarR2FolderTeam:        "team",
			AvatarR2FolderLeaderboard: "leaderboard",
			AvatarR2FolderArena:       "arena",
			AvatarR2FolderEvent:       "event",
			AvatarR2FolderMarket:      "market",
		}
		assertNames(t, AllAvatarR2Folder, want, AvatarR2Folder.String)
	})

	t.Run("page", func(t *testing.T) {
		want := map[PageR2Folder]string{
			PageR2FolderCollection:  "collection",
			PageR2FolderGame:        "game",
			PageR2FolderUoi:         "uoi",
			PageR2FolderUser:        "user",
			PageR2FolderTeam:        "team",
			PageR2FolderLeaderboard: "leaderboard",
			PageR2FolderArena:       "arena",
			PageR2FolderEvent:       "event",
			PageR2FolderLoi:         "loi",
			PageR2FolderLocation:    "location",
			PageR2FolderMarket:      "market",
		}
		assertNames(t, AllPageR2Folder, want, PageR2Folder.String)
	})

	t.Run("subject", func(t *testing.T) {
		want := map[SubjectR2Folder]string{
			SubjectR2FolderPost:     "post",
			SubjectR2FolderComment:  "comment",
			SubjectR2FolderReply:    "reply",
			SubjectR2FolderRating:   "rating",
			SubjectR2FolderShoutout: "shoutout",
		}
		assertNames(t, AllSubjectR2Folder, want, SubjectR2Folder.String)
	})
}

// assertNames checks every member against an expected name and fails on any
// member the expectation doesn't cover, so adding a folder means updating
// the pinned list.
func assertNames[T r2Folder](t *testing.T, all []T, want map[T]string, str func(T) string) {
	t.Helper()
	if len(all) != len(want) {
		t.Errorf("expected %d folders, got %d - update the pinned names", len(want), len(all))
	}
	for _, member := range all {
		expected, ok := want[member]
		if !ok {
			t.Errorf("folder %d (%q) has no pinned name", uint8(member), str(member))
			continue
		}
		if got := str(member); got != expected {
			t.Errorf("folder %d: String() = %q, want %q", uint8(member), got, expected)
		}
	}
}
