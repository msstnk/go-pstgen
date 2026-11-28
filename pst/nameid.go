package pst

import (
	"encoding/hex"
	"sort"
)

// Property IDs assigned to named properties: 0x8000 plus wPropIdx of the NAMEID record ([MS-PST] 2.4.7.1). The comments give each
// property's name and long ID (LID) as defined in [MS-OXPROPS]; names, LIDs and property sets were checked against it. The first ones are in the NameToIDMap of the empty PST (nameid_base.go);
// the ones from propLocation are appended by nameToIDNode, so the IDs must stay in this order.
const (
	// PSETID_Appointment
	propBusyStatus  = 0x8000 // PidLidBusyStatus 0x8205
	propRecurring   = 0x8001 // PidLidRecurring 0x8223
	propApptStart   = 0x8004 // PidLidAppointmentStartWhole 0x820D
	propApptEnd     = 0x8005 // PidLidAppointmentEndWhole 0x820E
	propClipStart   = 0x8006 // PidLidClipStart 0x8235
	propClipEnd     = 0x8007 // PidLidClipEnd 0x8236
	propReminderSet = 0x8017 // PidLidReminderSet 0x8503 (PSETID_Common)

	propLocation       = 0x8023 // PidLidLocation 0x8208
	propApptSubType    = 0x8024 // PidLidAppointmentSubType 0x8215
	propApptStateFlags = 0x8025 // PidLidAppointmentStateFlags 0x8217
	propReminderDelta  = 0x8026 // PidLidReminderDelta 0x8501 (PSETID_Common)
	propCommonStart    = 0x8027 // PidLidCommonStart 0x8516 (PSETID_Common)
	propCommonEnd      = 0x8028 // PidLidCommonEnd 0x8517 (PSETID_Common)
	propApptDuration   = 0x8029 // PidLidAppointmentDuration 0x8213
	propResponseStatus = 0x802A // PidLidResponseStatus 0x8218
	propReplyTime      = 0x802B // PidLidAppointmentReplyTime 0x8220

	// Added to match the calendar items of a Purview export; see addedNames.
	propSendAsIcal     = 0x802C // PidLidSendMeetingAsIcal 0x8200
	propApptSequence   = 0x802D // PidLidAppointmentSequence 0x8201
	propApptAuxFlags   = 0x802E // PidLidAppointmentAuxiliaryFlags 0x8207
	propApptColor      = 0x802F // PidLidAppointmentColor 0x8214
	propIntendedBusy   = 0x8030 // PidLidIntendedBusyStatus 0x8224
	propFInvited       = 0x8031 // PidLidFInvited 0x8229
	propRecurPattern   = 0x8032 // PidLidRecurrencePattern 0x8232
	propTZDescription  = 0x8033 // PidLidTimeZoneDescription 0x8234
	propProposalNumber = 0x8034 // PidLidAppointmentProposalNumber 0x8259
	propNotAllowPropos = 0x8035 // PidLidAppointmentNotAllowPropose 0x825A
	propTZStartDisplay = 0x8036 // PidLidAppointmentTimeZoneDefinitionStartDisplay 0x825E
	propTZEndDisplay   = 0x8037 // PidLidAppointmentTimeZoneDefinitionEndDisplay 0x825F
	propReminderTime   = 0x8038 // PidLidReminderTime 0x8502 (PSETID_Common)
	propPrivate        = 0x8039 // PidLidPrivate 0x8506 (PSETID_Common)
	propSideEffects    = 0x803A // PidLidSideEffects 0x8510 (PSETID_Common)
	propGlobalObjectID = 0x803B // PidLidGlobalObjectId 0x0003 (PSETID_Meeting)
	propCleanGOID      = 0x803C // PidLidCleanGlobalObjectId 0x0023 (PSETID_Meeting)
	propIsRecurring    = 0x803D // PidLidIsRecurring 0x0005 (PSETID_Meeting)
	propIsException    = 0x803E // PidLidIsException 0x000A (PSETID_Meeting)

	// The Net Meeting fields ([MS-OXPROPS] 2.66 and following), which Outlook sets to 0 / "" on every appointment.
	propConferencingType = 0x803F // PidLidConferencingType 0x8241: 0 = Windows NetMeeting
	propDirectory        = 0x8040 // PidLidDirectory 0x8242
	propOrganizerAlias   = 0x8041 // PidLidOrganizerAlias 0x8243
	propAutoStartWhen    = 0x8042 // PidLidAutoStartWhen 0x8245
	propCollaborateDoc   = 0x8043 // PidLidCollaborateDoc 0x8247
	propNetShowURL       = 0x8044 // PidLidNetShowUrl 0x8248
	propOnlinePassword   = 0x8045 // PidLidOnlinePassword 0x8249

	propProposedDuration = 0x8046 // PidLidAppointmentProposedDuration 0x8256
	propCounterProposal  = 0x8047 // PidLidAppointmentCounterProposal 0x8257

	// Already in the NameToIDMap of the empty PST.
	propRecurrenceType = 0x8002 // PidLidRecurrenceType 0x8231
)

// Indexes into the GUID stream of the empty PST ([MS-PST] 2.4.7.2). A NAMEID's wGuid is the index plus 3 ([MS-PST] 2.4.7.1; values
// 1 and 2 are the well-known PS_MAPI and PS_PUBLIC_STRINGS), and the 16-bit field holding it is wGuid<<1 | N with N = 0 for the
// numeric names used here.
const (
	nameGUIDAppointment = 0 // 00062002-0000-0000-C000-000000000046
	nameGUIDCommon      = 2 // 00062008-0000-0000-C000-000000000046
	nameGUIDMeeting     = 6 // 6ED8DA90-450B-101B-98DA-00AA003F1305, appended to the GUID stream (meetingGUID)
)

// meetingGUID is PSETID_Meeting in the on-disk byte order, appended to the GUID stream of the empty PST (which has 6 GUIDs).
var meetingGUID = []byte{0x90, 0xda, 0xd8, 0x6e, 0x0b, 0x45, 0x1b, 0x10, 0x98, 0xda, 0x00, 0xaa, 0x00, 0x3f, 0x13, 0x05}

// namedProp is a numeric named property added to the empty PST's NameToIDMap: a NAMEID with N = 0, whose dwPropertyID is the LID
// ([MS-PST] 2.4.7.1).
type namedProp struct {
	lid  uint32
	guid int
	id   uint16
}

var addedNames = []namedProp{
	{0x8208, nameGUIDAppointment, propLocation},
	{0x8215, nameGUIDAppointment, propApptSubType},
	{0x8217, nameGUIDAppointment, propApptStateFlags},
	{0x8501, nameGUIDCommon, propReminderDelta},
	{0x8516, nameGUIDCommon, propCommonStart},
	{0x8517, nameGUIDCommon, propCommonEnd},
	{0x8213, nameGUIDAppointment, propApptDuration},
	{0x8218, nameGUIDAppointment, propResponseStatus},
	{0x8220, nameGUIDAppointment, propReplyTime},
	{0x8200, nameGUIDAppointment, propSendAsIcal},
	{0x8201, nameGUIDAppointment, propApptSequence},
	{0x8207, nameGUIDAppointment, propApptAuxFlags},
	{0x8214, nameGUIDAppointment, propApptColor},
	{0x8224, nameGUIDAppointment, propIntendedBusy},
	{0x8229, nameGUIDAppointment, propFInvited},
	{0x8232, nameGUIDAppointment, propRecurPattern},
	{0x8234, nameGUIDAppointment, propTZDescription},
	{0x8259, nameGUIDAppointment, propProposalNumber},
	{0x825A, nameGUIDAppointment, propNotAllowPropos},
	{0x825E, nameGUIDAppointment, propTZStartDisplay},
	{0x825F, nameGUIDAppointment, propTZEndDisplay},
	{0x8502, nameGUIDCommon, propReminderTime},
	{0x8506, nameGUIDCommon, propPrivate},
	{0x8510, nameGUIDCommon, propSideEffects},
	{0x0003, nameGUIDMeeting, propGlobalObjectID},
	{0x0023, nameGUIDMeeting, propCleanGOID},
	{0x0005, nameGUIDMeeting, propIsRecurring},
	{0x000A, nameGUIDMeeting, propIsException},
	{0x8241, nameGUIDAppointment, propConferencingType},
	{0x8242, nameGUIDAppointment, propDirectory},
	{0x8243, nameGUIDAppointment, propOrganizerAlias},
	{0x8245, nameGUIDAppointment, propAutoStartWhen},
	{0x8247, nameGUIDAppointment, propCollaborateDoc},
	{0x8248, nameGUIDAppointment, propNetShowURL},
	{0x8249, nameGUIDAppointment, propOnlinePassword},
	{0x8256, nameGUIDAppointment, propProposedDuration},
	{0x8257, nameGUIDAppointment, propCounterProposal},
}

// nameToIDNode builds the Name-to-ID map ([MS-PST] 2.4.7): a PC whose properties are not real properties but the streams of the map.
// 0x0001 PidTagNameidBucketCount (251), 0x0002 PidTagNameidStreamGuid, 0x0003 PidTagNameidStreamEntry, 0x0004 PidTagNameidStreamString,
// and one binary property per used hash bucket from PidTagNameidBucketBase 0x1000 ([MS-PST] 2.4.7.5). The map is the empty PST's
// plus addedNames.
func nameToIDNode(sc *subCtx) [][]byte {
	entries := mustHex(nameIDEntries)
	buckets := map[uint16][]byte{}
	var tags []uint16
	for _, b := range nameIDHash {
		buckets[b.tag] = mustHex(b.data)
		tags = append(tags, b.tag)
	}
	for _, n := range addedNames {
		wGUID := uint16(n.guid+3) << 1
		var rec [8]byte
		le.PutUint32(rec[0:], n.lid)
		le.PutUint16(rec[4:], wGUID)
		le.PutUint16(rec[6:], n.id-0x8000)
		entries = append(entries, rec[:]...)
		// Bucket = (dwPropertyID ^ low 16 bits of the second DWORD of the NAMEID) % bucket count ([MS-PST] 2.4.7.5). For a numeric
		// name the bucket record is the NAMEID itself.
		tag := uint16(0x1000 + (n.lid^uint32(wGUID))%nameIDBuckets)
		if _, ok := buckets[tag]; !ok {
			tags = append(tags, tag)
		}
		buckets[tag] = append(buckets[tag], rec[:]...)
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i] < tags[j] })

	props := []Prop{
		PInt32(0x0001, nameIDBuckets),
		PBin(0x0002, append(mustHex(nameIDGUIDs), meetingGUID...)), PBin(0x0003, entries), PBin(0x0004, mustHex(nameIDStrings)),
	}
	for _, t := range tags {
		props = append(props, PBin(t, buckets[t]))
	}
	return buildPC(props, sc)
}

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}
