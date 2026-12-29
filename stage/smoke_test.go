package stage_test

import (
	"bytes"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"

	memorypack "github.com/arisu-archive/memorypack-go/v2"

	"github.com/arisu-archive/arona-dao/stage"
)

// Independently verified numeric enum IDs and union tags from Global 1.96.484093 DiffableCs .cs sources.
const (
	csGroundEventOperatorOR                 int32  = 1 // MX/Logic/Battles/GroundEventOperatorType.cs
	csAllClearConditionAllSpawnedEnemyDied  int32  = 1 // MX/Logic/Battles/AllClearCondition.cs
	csShapeTypeOBB                          int32  = 7 // MX/Core/Physics2D/Shapes/ShapeType.cs
	csGroundCommandActivateMovingAreaTag    uint16 = 2
	csGroundCommandWaveTag                  uint16 = 58
	csGroundCommandSetLimitBreakGaugeTag    uint16 = 70
	csSpawnPointTag                         uint16 = 0
	csUnknownUnionTag                       uint16 = 249
	csShapeSpecificationUnmanagedByteLength        = 48
	csEntityIDUnique                        int32  = 0x01020304
)

type walkableShapeMode int

const (
	walkableShapeNull walkableShapeMode = iota
	walkableShapeEmpty
	walkableShapeOneElement
)

type stagePayloadConfig struct {
	walkableMode      walkableShapeMode
	commandHeightBits uint32
	commandTag        uint16
	spawnPointTag     uint16
}

func defaultStagePayloadConfig() stagePayloadConfig {
	return stagePayloadConfig{
		walkableMode:      walkableShapeNull,
		commandHeightBits: math.Float32bits(2.75),
		commandTag:        csGroundCommandActivateMovingAreaTag,
		spawnPointTag:     csSpawnPointTag,
	}
}

func writeObjectHeader(t *testing.T, w *memorypack.Writer, memberCount int) {
	t.Helper()
	if err := w.WriteObjectHeader(memberCount); err != nil {
		t.Fatalf("WriteObjectHeader(%d): %v", memberCount, err)
	}
}

func writeVector2(w *memorypack.Writer, x, y float32) {
	w.WriteFloat32(x)
	w.WriteFloat32(y)
}

func writeVector3(w *memorypack.Writer, x, y, z float32) {
	w.WriteFloat32(x)
	w.WriteFloat32(y)
	w.WriteFloat32(z)
}

func writeEmptyCollections(w *memorypack.Writer, count int) {
	for range count {
		w.WriteCollectionHeader(0)
	}
}

func writeLimitBreakGaugeCommand(t *testing.T, w *memorypack.Writer) {
	t.Helper()
	w.WriteUnionHeader(csGroundCommandSetLimitBreakGaugeTag)
	// GroundCommandBase (2) + GroundCommandSetLimitBreakGauge (13) = 15 members.
	// UIPath (slot 2) precedes PrefabPath (slot 3) per Global 1.96.484093 wire-order.json.
	writeObjectHeader(t, w, 15)
	w.WriteString("cmd-limit-break")               // 0: CommandID
	w.WriteBool(true)                              // 1: WaitExecuteEnd
	w.WriteString("UI/LimitBreakGaugeUI")          // 2: UIPath (distinct from PrefabPath)
	w.WriteString("Prefabs/LimitBreakGaugePrefab") // 3: PrefabPath
	w.WriteBool(true)                              // 4: NotUseDefaultSkillSlotUI
	w.WriteInt64(30000)                            // 5: MaxGauge
	w.WriteInt64(4500)                             // 6: DefaultGauge
	w.WriteCollectionHeader(0)                     // 7: GainRules
	w.WriteInt64(10099)                            // 8: characterId
	w.WriteInt32(90)                               // 9: characterLevel
	w.WriteInt32(5)                                // 10: characterGrade
	w.WriteCollectionHeader(0)                     // 11: LimitBreakSkills
	w.WriteCollectionHeader(0)                     // 12: LockRules
	w.WriteCollectionHeader(0)                     // 13: AdditionalUIDataParameters
	w.WriteCollectionHeader(0)                     // 14: AdditionalUIDecoParameters
}

func writeWaveCommand(t *testing.T, w *memorypack.Writer) {
	t.Helper()
	w.WriteUnionHeader(csGroundCommandWaveTag)
	// GroundCommandBase (2) + GroundCommandWave (5) = 7 members.
	// IsClearLastWave (slot 5) precedes TotalCount (slot 6) per Global 1.96.484093 wire-order.json.
	writeObjectHeader(t, w, 7)
	w.WriteString("cmd-wave")                            // 0: CommandID
	w.WriteBool(false)                                   // 1: WaitExecuteEnd
	w.WriteString("wave-unique-01")                      // 2: UniqueId
	w.WriteInt32(csAllClearConditionAllSpawnedEnemyDied) // 3: ClearCondition (AllSpawnedEnemyDied=1)
	w.WriteCollectionHeader(0)                           // 4: Waves
	w.WriteBool(true)                                    // 5: IsClearLastWave (0x01)
	w.WriteInt32(513)                                    // 6: TotalCount (0x01 0x02 0x00 0x00)
}

func writeShapeSpecificationUnmanaged(t *testing.T, w *memorypack.Writer) {
	t.Helper()
	before := len(w.GetBytes())
	// Unmanaged 48-byte sequential layout (no object header).
	w.WriteInt32(csShapeTypeOBB) // 0x00: Type (OBB=7)
	writeVector2(w, 1.25, -3.5)  // 0x04: PositionOffset
	w.WriteInt32(45)             // 0x0C: AngleOffset
	w.WriteFloat32(2.5)          // 0x10: CircleRadius
	w.WriteFloat32(6.25)         // 0x14: DonutOuterRadius
	w.WriteFloat32(1.75)         // 0x18: DonutInnerRadius
	w.WriteInt32(90)             // 0x1C: DonutAngle
	w.WriteFloat32(7.5)          // 0x20: FanRadius
	w.WriteInt32(120)            // 0x24: FanAngle
	w.WriteFloat32(10.5)         // 0x28: OBBWidth
	w.WriteFloat32(14.75)        // 0x2C: OBBHeight
	written := len(w.GetBytes()) - before
	if written != csShapeSpecificationUnmanagedByteLength {
		t.Fatalf("ShapeSpecification wrote %d bytes, want %d", written, csShapeSpecificationUnmanagedByteLength)
	}
}

func writeSpawnPoint(t *testing.T, w *memorypack.Writer, tag uint16) {
	t.Helper()
	w.WriteUnionHeader(tag)
	// Entity (4) + GroundPoint (5) + SpawnPointBase (4) + SpawnPoint (1) = 14 members.
	writeObjectHeader(t, w, 14)
	w.WriteInt32(csEntityIDUnique) // 0: EntityId (unmanaged 4-byte private int uniqueId, no object header)
	w.WriteBool(true)              // 1: Active
	w.WriteCollectionHeader(1)     // 2: ConditionIdList
	w.WriteString("cond-spawn-1")
	w.WriteCollectionHeader(1) // 3: CommandIdList
	w.WriteString("cmd-spawn-1")
	w.WriteInt32(12)            // 4: TileX
	w.WriteInt32(34)            // 5: TileY
	w.WriteFloat32(1.25)        // 6: PositionHeight
	writeVector2(w, 5.5, 6.5)   // 7: Position
	writeVector2(w, 0.5, -0.5)  // 8: Direction
	w.WriteUint16(7)            // 9: SpawnAIGroupId
	writeEmptyCollections(w, 3) // 10..12: SpawnConditionIdList, SpawnCommandIdList, MovePoints
	writeObjectHeader(t, w, 5)  // 13: SpawnData
	w.WriteString("enemy_boss") // 0: SpawnTemplateId
	w.WriteInt64(9001)          // 1: CostumeId
	w.WriteInt32(42)            // 2: AIId
	w.WriteBool(true)           // 3: AppearAction
	writeObjectHeader(t, w, 4)  // 4: SkillLevel
	w.WriteCollectionHeader(1)  // 0: ExSkill
	w.WriteInt32(5)
	w.WriteCollectionHeader(1) // 1: PublicSkill
	w.WriteInt32(7)
	w.WriteCollectionHeader(1) // 2: PassiveSkill
	w.WriteInt32(8)
	w.WriteCollectionHeader(1) // 3: ExtraPassiveSkill
	w.WriteInt32(10)
}

func writeMovingArea(t *testing.T, w *memorypack.Writer, cfg stagePayloadConfig) {
	t.Helper()
	// MovingArea has 21 members.
	writeObjectHeader(t, w, 21)
	switch cfg.walkableMode {
	case walkableShapeNull:
		w.WriteNullCollectionHeader() // 0: WalkableMovingAreaList (nil)
	case walkableShapeEmpty:
		w.WriteCollectionHeader(0) // 0: WalkableMovingAreaList (empty non-nil)
	case walkableShapeOneElement:
		w.WriteCollectionHeader(1) // 0: WalkableMovingAreaList (1 opaque Shape -> error)
		w.WriteByte(0)
	default:
		t.Fatalf("unsupported walkableShapeMode: %d", cfg.walkableMode)
	}
	w.WriteNullCollectionHeader() // 1: PreviousWalkableMovingAreaList
	w.WriteCollectionHeader(1)    // 2: ConnectedSpawnPointList
	writeSpawnPoint(t, w, cfg.spawnPointTag)
	writeEmptyCollections(w, 6) // 3..8: Added/Removed/HeightChanged X/Y lists
	writeVector2(w, 2.0, 3.0)   // 9: Position2D
	writeVector2(w, 0.0, 1.0)   // 10: Direction2D
	w.WriteFloat32(4.25)        // 11: Height
	w.WriteFloat32(3.75)        // 12: PreviousHeight
	writeVector2(w, 1.0, 2.0)   // 13: InitialPosition2D
	writeVector2(w, 1.0, 0.0)   // 14: InitialDirection2D
	w.WriteFloat32(0.5)         // 15: InitialHeight
	w.WriteBool(true)           // 16: ApplyCumulativeHeight
	w.WriteBool(false)          // 17: RestoreHeightWhenOutOfArea
	w.WriteBool(true)           // 18: MoveAirUnit
	w.WriteBool(false)          // 19: MoveCameraRail
	w.WriteBool(true)           // 20: KeepCameraRailPointDirectionUnchanged
}

func writeActivateMovingAreaCommand(t *testing.T, w *memorypack.Writer, cfg stagePayloadConfig) {
	t.Helper()
	w.WriteUnionHeader(cfg.commandTag)
	// GroundCommandBase (2) + GroundCommandActivateMovingArea (21) = 23 members.
	writeObjectHeader(t, w, 23)
	w.WriteString("cmd-moving-area")     // 0: CommandID
	w.WriteBool(true)                    // 1: WaitExecuteEnd
	w.WriteString("root-motion-01")      // 2: propRootMotionName
	w.WriteString("anim-slide-01")       // 3: animationName
	w.WriteInt32(3)                      // 4: repeatCount
	writeVector2(w, 1.5, -2.25)          // 5: Center
	writeVector2(w, 0.0, 1.0)            // 6: Direction
	w.WriteUint32(cfg.commandHeightBits) // 7: Height (exact IEEE-754 float32 bits)
	w.WriteCollectionHeader(1)           // 8: WalkableMovingAreaSpecList
	writeShapeSpecificationUnmanaged(t, w)
	w.WriteCollectionHeader(1) // 9: ConnectedSpawnPointBaseCommandIdList
	w.WriteString("cmd-spawn-linked")
	w.WriteBool(true)           // 10: ApplyCumulativeHeight
	w.WriteBool(false)          // 11: RestoreHeightWhenOutOfArea
	w.WriteBool(true)           // 12: MoveAirUnit
	w.WriteBool(false)          // 13: MoveCameraRail
	w.WriteBool(true)           // 14: KeepCameraRailPointDirectionUnchanged
	writeEmptyCollections(w, 6) // 15..20: Added/Removed/HeightChanged X/Y lists
	w.WriteBool(true)           // 21: DrawBattleGizmo
	writeMovingArea(t, w, cfg)  // 22: MovingArea
}

func buildStageSaveDataPayload(t *testing.T, cfg stagePayloadConfig) []byte {
	t.Helper()
	w := memorypack.NewWriter(512)
	// StageSaveData has 6 members.
	writeObjectHeader(t, w, 6)
	w.WriteString("1.96.484093") // 0: Version
	// 1: Global (GlobalSaveData: 2 members).
	writeObjectHeader(t, w, 2)
	writeVector3(w, 1.0, 2.0, 3.0) // 0: Position
	w.WriteCollectionHeader(1)     // 1: Events
	// GroundEvent has 4 members.
	writeObjectHeader(t, w, 4)
	w.WriteString("StageSmokeEvent")      // 0: EventName
	w.WriteInt32(csGroundEventOperatorOR) // 1: Operator (OR=1)
	w.WriteCollectionHeader(0)            // 2: Conditions
	w.WriteCollectionHeader(3)            // 3: Commands
	writeLimitBreakGaugeCommand(t, w)
	writeWaveCommand(t, w)
	writeActivateMovingAreaCommand(t, w, cfg)
	writeEmptyCollections(w, 4) // 2..5: Sections, Formations, EnemyFormations, TemporaryCanUseSkillAreas
	return slices.Clone(w.GetBytes())
}

func decodeJSONMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var out map[string]any
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("decode JSON: %v (raw=%s)", err, string(raw))
	}
	return out
}

func assertJSONInt(t *testing.T, obj map[string]any, key string, want int64) {
	t.Helper()
	val, ok := obj[key]
	if !ok {
		t.Fatalf("missing JSON key %q in %v", key, obj)
	}
	num, ok := val.(json.Number)
	if !ok {
		t.Fatalf("JSON key %q has type %T (%v), want numeric json.Number", key, val, val)
	}
	got, err := num.Int64()
	if err != nil {
		t.Fatalf("JSON key %q value %q is not an integer: %v", key, num, err)
	}
	if got != want {
		t.Fatalf("JSON key %q = %d, want %d", key, got, want)
	}
}

func assertJSONType(t *testing.T, v any, wantType string) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal(%T): %v", v, err)
	}
	obj := decodeJSONMap(t, raw)
	if obj["$type"] != wantType {
		t.Fatalf("$type = %v, want %q", obj["$type"], wantType)
	}
	return obj
}

func assertLimitBreakGaugeCommand(t *testing.T, cmd stage.GroundCommand) {
	t.Helper()
	lb, ok := cmd.(*stage.GroundCommandSetLimitBreakGauge)
	if !ok {
		t.Fatalf("command[0] type = %T, want *stage.GroundCommandSetLimitBreakGauge", cmd)
	}
	if lb.CommandID == nil || *lb.CommandID != "cmd-limit-break" || !lb.WaitExecuteEnd {
		t.Fatalf("unexpected GroundCommandBase: %+v", lb.GroundCommandBase)
	}
	if lb.UIPath == nil || *lb.UIPath != "UI/LimitBreakGaugeUI" {
		t.Fatalf("UIPath = %v, want %q", lb.UIPath, "UI/LimitBreakGaugeUI")
	}
	if lb.PrefabPath == nil || *lb.PrefabPath != "Prefabs/LimitBreakGaugePrefab" {
		t.Fatalf("PrefabPath = %v, want %q", lb.PrefabPath, "Prefabs/LimitBreakGaugePrefab")
	}
	if !lb.NotUseDefaultSkillSlotUI || lb.MaxGauge != 30000 || lb.DefaultGauge != 4500 ||
		lb.CharacterId != 10099 || lb.CharacterLevel != 90 || lb.CharacterGrade != 5 {
		t.Fatalf("unexpected GroundCommandSetLimitBreakGauge fields: %+v", lb)
	}
	assertJSONType(t, lb, "GroundCommandSetLimitBreakGauge")
}

func assertWaveCommand(t *testing.T, cmd stage.GroundCommand) {
	t.Helper()
	wave, ok := cmd.(*stage.GroundCommandWave)
	if !ok {
		t.Fatalf("command[1] type = %T, want *stage.GroundCommandWave", cmd)
	}
	if wave.CommandID == nil || *wave.CommandID != "cmd-wave" || wave.WaitExecuteEnd {
		t.Fatalf("unexpected GroundCommandWave base: %+v", wave.GroundCommandBase)
	}
	if wave.UniqueId == nil || *wave.UniqueId != "wave-unique-01" {
		t.Fatalf("UniqueId = %v, want %q", wave.UniqueId, "wave-unique-01")
	}
	if wave.ClearCondition != stage.AllClearCondition_AllSpawnedEnemyDied {
		t.Fatalf("ClearCondition = %d, want AllSpawnedEnemyDied (%d)", wave.ClearCondition, stage.AllClearCondition_AllSpawnedEnemyDied)
	}
	if !wave.IsClearLastWave || wave.TotalCount != 513 {
		t.Fatalf("IsClearLastWave=%v TotalCount=%d, want true and 513", wave.IsClearLastWave, wave.TotalCount)
	}
	obj := assertJSONType(t, wave, "GroundCommandWave")
	assertJSONInt(t, obj, "ClearCondition", int64(csAllClearConditionAllSpawnedEnemyDied))
}

func assertShapeSpecification(t *testing.T, spec stage.ShapeSpecification) {
	t.Helper()
	want := stage.ShapeSpecification{
		Type:             stage.ShapeType_OBB,
		PositionOffset:   stage.Vector2{X: 1.25, Y: -3.5},
		AngleOffset:      45,
		CircleRadius:     2.5,
		DonutOuterRadius: 6.25,
		DonutInnerRadius: 1.75,
		DonutAngle:       90,
		FanRadius:        7.5,
		FanAngle:         120,
		OBBWidth:         10.5,
		OBBHeight:        14.75,
	}
	if spec != want {
		t.Fatalf("ShapeSpecification = %+v, want %+v", spec, want)
	}
	raw, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("json.Marshal(ShapeSpecification): %v", err)
	}
	assertJSONInt(t, decodeJSONMap(t, raw), "Type", int64(csShapeTypeOBB))
}

func assertSpawnPoint(t *testing.T, spBase stage.SpawnPointBase) {
	t.Helper()
	sp, ok := spBase.(*stage.SpawnPoint)
	if !ok {
		t.Fatalf("ConnectedSpawnPointList[0] type = %T, want *stage.SpawnPoint", spBase)
	}
	if sp.EntityId.UniqueId != csEntityIDUnique {
		t.Fatalf("EntityId.UniqueId = %#x, want %#x", sp.EntityId.UniqueId, csEntityIDUnique)
	}
	if !sp.Active {
		t.Fatal("SpawnPoint.Active = false, want true")
	}
	if len(sp.ConditionIdList) != 1 || sp.ConditionIdList[0] == nil || *sp.ConditionIdList[0] != "cond-spawn-1" {
		t.Fatalf("ConditionIdList = %+v, want [cond-spawn-1]", sp.ConditionIdList)
	}
	if sp.TileX != 12 || sp.TileY != 34 || sp.PositionHeight != 1.25 || sp.SpawnAIGroupId != 7 {
		t.Fatalf("unexpected GroundPoint/SpawnPointBase fields: %+v", sp)
	}
	if sp.SpawnData.SpawnTemplateId == nil || *sp.SpawnData.SpawnTemplateId != "enemy_boss" ||
		sp.SpawnData.CostumeId != 9001 || sp.SpawnData.AIId != 42 || !sp.SpawnData.AppearAction {
		t.Fatalf("unexpected SpawnData: %+v", sp.SpawnData)
	}
	if !slices.Equal(sp.SpawnData.SkillLevel.ExSkill, []int32{5}) ||
		!slices.Equal(sp.SpawnData.SkillLevel.ExtraPassiveSkill, []int32{10}) {
		t.Fatalf("unexpected SkillLevel: %+v", sp.SpawnData.SkillLevel)
	}
	assertJSONType(t, sp, "SpawnPoint")
}

func assertActivateMovingAreaCommand(t *testing.T, cmd stage.GroundCommand) {
	t.Helper()
	maCmd, ok := cmd.(*stage.GroundCommandActivateMovingArea)
	if !ok {
		t.Fatalf("command[2] type = %T, want *stage.GroundCommandActivateMovingArea", cmd)
	}
	if len(maCmd.WalkableMovingAreaSpecList) != 1 {
		t.Fatalf("WalkableMovingAreaSpecList len = %d, want 1", len(maCmd.WalkableMovingAreaSpecList))
	}
	assertShapeSpecification(t, maCmd.WalkableMovingAreaSpecList[0])
	if len(maCmd.ConnectedSpawnPointBaseCommandIdList) != 1 ||
		maCmd.ConnectedSpawnPointBaseCommandIdList[0] == nil ||
		*maCmd.ConnectedSpawnPointBaseCommandIdList[0] != "cmd-spawn-linked" {
		t.Fatalf("ConnectedSpawnPointBaseCommandIdList = %+v, want [cmd-spawn-linked]", maCmd.ConnectedSpawnPointBaseCommandIdList)
	}
	if !maCmd.ApplyCumulativeHeight || maCmd.RestoreHeightWhenOutOfArea || !maCmd.MoveAirUnit ||
		maCmd.MoveCameraRail || !maCmd.KeepCameraRailPointDirectionUnchanged || !maCmd.DrawBattleGizmo {
		t.Fatalf("unexpected trailing bools after ShapeSpecification: %+v", maCmd)
	}
	if maCmd.MovingArea == nil {
		t.Fatal("MovingArea is nil, want non-nil")
	}
	if maCmd.MovingArea.WalkableMovingAreaList != nil {
		t.Fatalf("WalkableMovingAreaList = %#v, want nil", maCmd.MovingArea.WalkableMovingAreaList)
	}
	if len(maCmd.MovingArea.ConnectedSpawnPointList) != 1 {
		t.Fatalf("ConnectedSpawnPointList len = %d, want 1", len(maCmd.MovingArea.ConnectedSpawnPointList))
	}
	assertSpawnPoint(t, maCmd.MovingArea.ConnectedSpawnPointList[0])
	assertJSONType(t, maCmd, "GroundCommandActivateMovingArea")
}

func TestDecodeStageSaveDataWireOrderUnmanagedAndJSON(t *testing.T) {
	t.Parallel()

	decoded, err := stage.DecodeStageSaveData(buildStageSaveDataPayload(t, defaultStagePayloadConfig()))
	if err != nil {
		t.Fatalf("DecodeStageSaveData failed: %v", err)
	}
	if decoded == nil || decoded.Version == nil || *decoded.Version != "1.96.484093" {
		t.Fatalf("unexpected StageSaveData root: %+v", decoded)
	}
	if decoded.Global == nil || len(decoded.Global.Events) != 1 {
		t.Fatalf("unexpected GlobalSaveData: %+v", decoded.Global)
	}

	ev := decoded.Global.Events[0]
	if ev.Operator != stage.GroundEventOperatorType_OR {
		t.Fatalf("GroundEvent.Operator = %d, want OR (%d)", ev.Operator, stage.GroundEventOperatorType_OR)
	}
	evJSON, marshalErr := json.Marshal(ev)
	if marshalErr != nil {
		t.Fatalf("json.Marshal(GroundEvent): %v", marshalErr)
	}
	assertJSONInt(t, decodeJSONMap(t, evJSON), "Operator", int64(csGroundEventOperatorOR))

	if len(ev.Commands) != 3 {
		t.Fatalf("GroundEvent.Commands len = %d, want 3", len(ev.Commands))
	}
	assertLimitBreakGaugeCommand(t, ev.Commands[0])
	assertWaveCommand(t, ev.Commands[1])
	assertActivateMovingAreaCommand(t, ev.Commands[2])
}

func TestDecodeStageSaveDataOpaqueShapeList(t *testing.T) {
	t.Parallel()

	t.Run("null_list_decodes_to_nil", func(t *testing.T) {
		t.Parallel()

		cfg := defaultStagePayloadConfig()
		cfg.walkableMode = walkableShapeNull
		decoded, err := stage.DecodeStageSaveData(buildStageSaveDataPayload(t, cfg))
		if err != nil {
			t.Fatalf("DecodeStageSaveData(null Shape list) failed: %v", err)
		}
		maCmd, ok := decoded.Global.Events[0].Commands[2].(*stage.GroundCommandActivateMovingArea)
		if !ok {
			t.Fatalf("command[2] type = %T, want *stage.GroundCommandActivateMovingArea", decoded.Global.Events[0].Commands[2])
		}
		if maCmd.MovingArea.WalkableMovingAreaList != nil {
			t.Fatalf("WalkableMovingAreaList = %#v, want nil", maCmd.MovingArea.WalkableMovingAreaList)
		}
	})

	t.Run("empty_list_decodes_to_non_nil_empty_slice", func(t *testing.T) {
		t.Parallel()

		cfg := defaultStagePayloadConfig()
		cfg.walkableMode = walkableShapeEmpty
		decoded, err := stage.DecodeStageSaveData(buildStageSaveDataPayload(t, cfg))
		if err != nil {
			t.Fatalf("DecodeStageSaveData(empty Shape list) failed: %v", err)
		}
		maCmd, ok := decoded.Global.Events[0].Commands[2].(*stage.GroundCommandActivateMovingArea)
		if !ok {
			t.Fatalf("command[2] type = %T, want *stage.GroundCommandActivateMovingArea", decoded.Global.Events[0].Commands[2])
		}
		list := maCmd.MovingArea.WalkableMovingAreaList
		if list == nil || len(list) != 0 {
			t.Fatalf("WalkableMovingAreaList = %#v, want non-nil empty slice", list)
		}
	})

	t.Run("non_empty_list_returns_shape_error", func(t *testing.T) {
		t.Parallel()

		cfg := defaultStagePayloadConfig()
		cfg.walkableMode = walkableShapeOneElement
		_, err := stage.DecodeStageSaveData(buildStageSaveDataPayload(t, cfg))
		if err == nil || !strings.Contains(err.Error(), "Shape") {
			t.Fatalf("DecodeStageSaveData(1 Shape element) err = %v, want error mentioning Shape", err)
		}
	})
}

func TestDecodeStageSaveDataNullRoot(t *testing.T) {
	t.Parallel()

	decoded, err := stage.DecodeStageSaveData([]byte{memorypack.NullObject})
	if err != nil {
		t.Fatalf("DecodeStageSaveData(NullObject) failed: %v", err)
	}
	if decoded != nil {
		t.Fatalf("DecodeStageSaveData(NullObject) = %+v, want nil", decoded)
	}
}

func TestDecodeStageSaveDataMalformedInputs(t *testing.T) {
	t.Parallel()

	valid := buildStageSaveDataPayload(t, defaultStagePayloadConfig())
	if _, err := stage.DecodeStageSaveData(valid); err != nil {
		t.Fatalf("valid control payload failed: %v", err)
	}

	unknownCmdCfg := defaultStagePayloadConfig()
	unknownCmdCfg.commandTag = csUnknownUnionTag

	unknownSpawnCfg := defaultStagePayloadConfig()
	unknownSpawnCfg.spawnPointTag = csUnknownUnionTag

	nanCfg := defaultStagePayloadConfig()
	nanCfg.commandHeightBits = math.Float32bits(float32(math.NaN()))

	posInfCfg := defaultStagePayloadConfig()
	posInfCfg.commandHeightBits = math.Float32bits(float32(math.Inf(1)))

	negInfCfg := defaultStagePayloadConfig()
	negInfCfg.commandHeightBits = math.Float32bits(float32(math.Inf(-1)))

	trailing := append(slices.Clone(valid), 0xAA)

	cases := []struct {
		name        string
		payload     []byte
		errContains string
	}{
		{name: "nil_input", payload: nil},
		{name: "empty_input", payload: []byte{}},
		{name: "truncated_input", payload: valid[:len(valid)/2]},
		{name: "unknown_ground_command_tag_249", payload: buildStageSaveDataPayload(t, unknownCmdCfg)},
		{name: "unknown_spawn_point_tag_249", payload: buildStageSaveDataPayload(t, unknownSpawnCfg)},
		{name: "trailing_extra_byte", payload: trailing, errContains: "trailing"},
		{name: "non_finite_nan", payload: buildStageSaveDataPayload(t, nanCfg), errContains: "non-finite"},
		{name: "non_finite_pos_inf", payload: buildStageSaveDataPayload(t, posInfCfg), errContains: "non-finite"},
		{name: "non_finite_neg_inf", payload: buildStageSaveDataPayload(t, negInfCfg), errContains: "non-finite"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := stage.DecodeStageSaveData(tc.payload)
			if err == nil {
				t.Fatalf("DecodeStageSaveData(%s) succeeded, want error", tc.name)
			}
			if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
				t.Fatalf("DecodeStageSaveData(%s) err = %v, want substring %q", tc.name, err, tc.errContains)
			}
		})
	}
}
