package pst

import (
	"testing"
	"time"
)

// Every named property of a meeting needs a NAMEID, and the NAMEIDs are numbered by their position in the entry stream.
func TestApptNamedPropsMapped(t *testing.T) {
	base := len(mustHex(nameIDEntries)) / 8
	for i, n := range addedNames {
		if want := uint16(0x8000 + base + i); n.id != want {
			t.Errorf("addedNames[%d] (LID %#x) has ID %#x, want %#x", i, n.lid, n.id, want)
		}
	}
	known := map[uint16]bool{}
	for id := 0x8000; id < 0x8000+base; id++ {
		known[uint16(id)] = true
	}
	for _, n := range addedNames {
		known[n.id] = true
	}
	if g := len(mustHex(nameIDGUIDs)) / 16; nameGUIDMeeting != g {
		t.Errorf("meeting GUID index %d, but the empty PST has %d GUIDs", nameGUIDMeeting, g)
	}
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	m := &Message{MessageID: "<a@b>", Submit: ts}
	seen := map[uint16]bool{}
	for _, p := range apptProps(&Appointment{Start: ts, End: ts.Add(time.Hour), Reply: ts, Location: "x"}, m) {
		if seen[p.ID] {
			t.Errorf("property %#04x set twice", p.ID)
		}
		seen[p.ID] = true
		if p.ID >= 0x8000 && !known[p.ID] {
			t.Errorf("named property %#04x has no NAMEID", p.ID)
		}
	}
}

func TestApptGlobalObjectID(t *testing.T) {
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	a := globalObjectID(&Message{MessageID: "<a@b>", Submit: ts})
	if len(a) != 56 || le.Uint32(a[36:]) != 16 || le.Uint64(a[20:]) != uint64(FileTime(ts)) {
		t.Errorf("bad GlobalObjectId %x", a)
	}
	if string(a) != string(globalObjectID(&Message{MessageID: "<a@b>", Submit: ts})) ||
		string(a[40:]) == string(globalObjectID(&Message{MessageID: "<c@d>", Submit: ts})[40:]) {
		t.Error("the UID must depend on the Message-ID only")
	}
	// header (4) + cbHeader bytes + one 66-byte TZRule; Outlook's "Tokyo Standard Time" one is 4 + 44 + 66 = 114 bytes.
	if want := 4 + int(le.Uint16(utcTimeZoneDefinition[2:])) + 66; len(utcTimeZoneDefinition) != want {
		t.Errorf("time zone definition is %d bytes, want %d", len(utcTimeZoneDefinition), want)
	}
}
