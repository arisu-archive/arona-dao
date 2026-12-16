package battle_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/arisu-archive/arona-flatbuffers/go/flatdata"

	memorypack "github.com/arisu-archive/memorypack-go/v2"

	"github.com/arisu-archive/arona-dao/battle"
)

// Independently verified numeric enum IDs from Global 1.96.484093 DiffableCs .cs sources.
const (
	csTargetSortCriteriaHPRate int32 = 3  // MX/Logic/Skills/TargetSortCriteria.cs
	csTargetSortOrderLowest    int32 = 2  // MX/Logic/BattleEntities/TargetSortOrder.cs
	csAutoUseConditionHpUnder  int32 = 2  // MX/Logic/Skills/AutoUseConditionType.cs
	csModifierCheckCasterAlly  int32 = 2  // MX/Logic/Data/ModifierCheckTarget.cs
	csManualSkillStrategyBuff  int32 = 2  // MX/Logic/Skills/Manual/ManualSkillTypes.cs
	csLogicEffectCategoryHeal  int32 = 2  // FlatData/LogicEffectCategory.cs
	csLogicEffectCategoryBuff  int32 = 3  // FlatData/LogicEffectCategory.cs
	csExtraStatInvokerMaxHP    int32 = 3  // MX/Logic/Skills/ExtraStatType.cs
	csBounceCheckTimingDefualt int32 = 0  // MX/Logic/Data/BounceConditionCheckTiming.cs
	csFlatDataStatAttackPower  int32 = 2  // FlatData/StatType.cs
	csFlatDataStatDefensePower int32 = 3  // FlatData/StatType.cs
	csFlatDataStatHealPower    int32 = 4  // FlatData/StatType.cs
	csFlatDataStatMoveSpeed    int32 = 13 // FlatData/StatType.cs
)

type wireBuilder struct {
	buf bytes.Buffer
}

func (w *wireBuilder) writeByte(v byte) {
	w.buf.WriteByte(v)
}

func (w *wireBuilder) writeBool(v bool) {
	if v {
		w.buf.WriteByte(1)
		return
	}
	w.buf.WriteByte(0)
}

func (w *wireBuilder) writeInt32(v int32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(v))
	w.buf.Write(b[:])
}

func (w *wireBuilder) writeUint32(v uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	w.buf.Write(b[:])
}

func (w *wireBuilder) writeInt64(v int64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	w.buf.Write(b[:])
}

func (w *wireBuilder) writeFloat32Bits(bits uint32) {
	w.writeUint32(bits)
}

func (w *wireBuilder) writeString(s string) {
	if s == "" {
		w.writeInt32(0)
		return
	}
	w.writeInt32(^int32(len(s)))
	w.writeInt32(int32(len(s)))
	w.buf.WriteString(s)
}

func (w *wireBuilder) writeNullString() {
	w.writeInt32(-1)
}

func (w *wireBuilder) bytes() []byte {
	return w.buf.Bytes()
}

func buildTargetSortRulePayload(sortStatID int32) []byte {
	var w wireBuilder
	// TargetSortRule has 8 fields with IsValid FIRST.
	w.writeByte(8)
	w.writeBool(true)                        // 0: IsValid (first)
	w.writeInt32(csTargetSortCriteriaHPRate) // 1: SortCriteria (HPRate=3)
	w.writeInt32(sortStatID)                 // 2: SortStat (FlatData.StatType)
	w.writeString("hp_ratio")                // 3: SortParameter
	w.writeInt32(csTargetSortOrderLowest)    // 4: OrderBy (Lowest=2)
	w.writeInt32(2)                          // 5: Reindexing
	w.writeInt32(3)                          // 6: AllowedSummonedCount
	w.writeBool(false)                       // 7: RandomTargetSelect
	return w.bytes()
}

func buildLogicEffectPayload() []byte {
	var w wireBuilder
	// Union tag 5 -> AddSkillCostEffectDAO (11 base fields + 1 derived field = 12).
	w.writeByte(5)
	w.writeByte(12)
	w.writeInt32(5)                         // Level
	w.writeString("CH0346_Ex01_Effect03")   // GroupId
	w.writeInt32(csLogicEffectCategoryBuff) // Category (Buff=3)
	w.writeString("tmpl_cost")              // TemplateId
	w.writeInt32(2)                         // Channel
	w.writeInt64(10000)                     // ApplyRate
	w.writeString("vfx_cost")               // CommonVisualId
	w.writeUint32(0x12345678)               // CommonVisualHash
	w.writeInt32(7)                         // PriorityWhenSameFrame
	w.writeBool(true)                       // CanApplyTSAInteractingCharacter
	w.writeBool(false)                      // CanApplyNotAliveTarget
	w.writeInt64(2500)                      // Amount
	return w.bytes()
}

func buildHealEffectPayload(bonusSourceID int32) []byte {
	var w wireBuilder
	// Union tag 35 -> HealEffectDAO (11 base fields + 10 derived fields = 21).
	w.writeByte(35)
	w.writeByte(21)
	w.writeInt32(8)                         // Level
	w.writeString("CH0346_Ex01_Heal01")     // GroupId
	w.writeInt32(csLogicEffectCategoryHeal) // Category (Heal=2)
	w.writeString("tmpl_heal")              // TemplateId
	w.writeInt32(1)                         // Channel
	w.writeInt64(10000)                     // ApplyRate
	w.writeNullString()                     // CommonVisualId
	w.writeUint32(0x0000007b)               // CommonVisualHash
	w.writeInt32(7)                         // PriorityWhenSameFrame
	w.writeBool(true)                       // CanApplyTSAInteractingCharacter
	w.writeBool(false)                      // CanApplyNotAliveTarget
	w.writeInt64(100)                       // Amount
	w.writeInt32(bonusSourceID)             // BonusSource (FlatData.StatType)
	w.writeInt64(200)                       // BonusRate
	w.writeInt32(csExtraStatInvokerMaxHP)   // ExtraStatSource (InvokerMaxHP=3)
	w.writeInt64(300)                       // ExtraStatRate
	w.writeNullString()                     // ChangeRateByCost
	w.writeBool(false)                      // ForceFloaterHide
	w.writeBool(true)                       // ApplyHealRate
	w.writeBool(false)                      // ApplyHealRateByArmorType
	w.writeBool(false)                      // ApplyHealRateByBulletType
	return w.bytes()
}

func buildSkillLogicPayload() []byte {
	var w wireBuilder
	// Union tag 0 -> ManualSkillDAO (2 base fields + 2 derived fields = 4).
	w.writeByte(0)
	w.writeByte(4)
	w.writeString("EX_Manual")              // Name
	w.writeString("CH0346_Ex01")            // SkillDataKey
	w.writeInt32(0)                         // Abilities (empty slice)
	w.writeInt32(csManualSkillStrategyBuff) // ManualSkillType (StrategyBuff=2)
	return w.bytes()
}

func buildSkillVisualPayload(durationBits uint32) []byte {
	var w wireBuilder
	// SkillVisualDAO has 8 fields.
	w.writeByte(8)
	w.writeString("VisualRoot")                // Name
	w.writeString("CH0346_Ex01_Vis")           // VisualDataKey
	w.writeString("Effects/Guide01")           // GuidePrefabPath
	w.writeInt32(0)                            // ActionEffects
	w.writeInt32(0)                            // EntityEffects
	w.writeInt32(0)                            // LogicEffectVisuals
	w.writeInt32(0)                            // BattleItems
	w.writeInt32(1)                            // ParticleEffectDatas (len 1)
	w.writeByte(5)                             // ParticleEffectDAO (5 fields)
	w.writeString("Burst")                     // ParticleEffectName
	w.writeString("Effects/Burst01")           // PrefabPath
	w.writeFloat32Bits(durationBits)           // Duration
	w.writeFloat32Bits(math.Float32bits(0.25)) // StartDelay
	w.writeInt32(0)                            // LinkedEffectPrefabPaths
	return w.bytes()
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

func TestTargetSortRuleIsValidFirst(t *testing.T) {
	t.Parallel()

	r := memorypack.NewReader(buildTargetSortRulePayload(csFlatDataStatDefensePower))
	var got battle.TargetSortRule
	if err := r.ReadValue(&got); err != nil {
		t.Fatalf("ReadValue(TargetSortRule) failed: %v", err)
	}
	if r.Remaining() != 0 {
		t.Fatalf("TargetSortRule remaining bytes = %d, want 0", r.Remaining())
	}
	if !got.IsValid {
		t.Fatal("TargetSortRule.IsValid = false, want true")
	}
	if got.SortCriteria != battle.TargetSortCriteria_HPRate {
		t.Fatalf("SortCriteria = %d, want TargetSortCriteria_HPRate (%d)", got.SortCriteria, battle.TargetSortCriteria_HPRate)
	}
	if got.SortStat != flatdata.StatTypeDefensePower {
		t.Fatalf("SortStat = %d, want flatdata.StatTypeDefensePower (%d)", got.SortStat, flatdata.StatTypeDefensePower)
	}
	if got.SortParameter == nil || *got.SortParameter != "hp_ratio" {
		t.Fatalf("SortParameter = %v, want %q", got.SortParameter, "hp_ratio")
	}
	if got.OrderBy != battle.TargetSortOrder_Lowest {
		t.Fatalf("OrderBy = %d, want TargetSortOrder_Lowest (%d)", got.OrderBy, battle.TargetSortOrder_Lowest)
	}
	if got.Reindexing != 2 || got.AllowedSummonedCount != 3 || got.RandomTargetSelect {
		t.Fatalf("unexpected trailing fields: %+v", got)
	}

	rawJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal(TargetSortRule) failed: %v", err)
	}
	obj := decodeJSONMap(t, rawJSON)
	assertJSONInt(t, obj, "SortCriteria", int64(csTargetSortCriteriaHPRate))
	assertJSONInt(t, obj, "SortStat", int64(csFlatDataStatDefensePower))
	assertJSONInt(t, obj, "OrderBy", int64(csTargetSortOrderLowest))
}

func TestAutoUseRuleDAOIsValidLast(t *testing.T) {
	t.Parallel()

	var w wireBuilder
	// AutoUseRuleDAO has 11 fields with IsValid LAST.
	w.writeByte(11)
	w.writeInt32(csAutoUseConditionHpUnder) // 0: ConditionType (HpUnder=2)
	w.writeString("5000")                   // 1: ConditionArgument
	w.writeInt32(csModifierCheckCasterAlly) // 2: ConditionCheckTarget (CasterAlly=2)
	w.writeInt64(1500)                      // 3: CoolTimeNotTrigger
	w.writeInt32(3)                         // 4: TryCount
	w.writeBool(true)                       // 5: ResetTryCountUseSkill
	w.writeInt32(10000)                     // 6: TriggerRate
	w.writeInt32(5)                         // 7: MaxTriggerCount
	w.writeBool(false)                      // 8: CheckMountStatus
	w.writeInt32(0)                         // 9: TryToUseSkillModifiers (empty slice)
	w.writeBool(true)                       // 10: IsValid (last)

	r := memorypack.NewReader(w.bytes())
	var got battle.AutoUseRuleDAO
	if err := r.ReadValue(&got); err != nil {
		t.Fatalf("ReadValue(AutoUseRuleDAO) failed: %v", err)
	}
	if r.Remaining() != 0 {
		t.Fatalf("AutoUseRuleDAO remaining bytes = %d, want 0", r.Remaining())
	}
	if !got.IsValid {
		t.Fatal("AutoUseRuleDAO.IsValid = false, want true")
	}
	if got.ConditionType != battle.AutoUseConditionType_HpUnder {
		t.Fatalf("ConditionType = %d, want AutoUseConditionType_HpUnder (%d)", got.ConditionType, battle.AutoUseConditionType_HpUnder)
	}
	if got.ConditionArgument == nil || *got.ConditionArgument != "5000" {
		t.Fatalf("ConditionArgument = %v, want %q", got.ConditionArgument, "5000")
	}
	if got.ConditionCheckTarget != battle.ModifierCheckTarget_CasterAlly {
		t.Fatalf("ConditionCheckTarget = %d, want ModifierCheckTarget_CasterAlly (%d)", got.ConditionCheckTarget, battle.ModifierCheckTarget_CasterAlly)
	}
	if got.CoolTimeNotTrigger != 1500 || got.TryCount != 3 || !got.ResetTryCountUseSkill ||
		got.TriggerRate != 10000 || got.MaxTriggerCount != 5 || got.CheckMountStatus {
		t.Fatalf("unexpected AutoUseRuleDAO fields: %+v", got)
	}

	rawJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal(AutoUseRuleDAO) failed: %v", err)
	}
	obj := decodeJSONMap(t, rawJSON)
	assertJSONInt(t, obj, "ConditionType", int64(csAutoUseConditionHpUnder))
	assertJSONInt(t, obj, "ConditionCheckTarget", int64(csModifierCheckCasterAlly))
}

func TestDecodeLogicEffectAndNumericEnumJSON(t *testing.T) {
	t.Parallel()

	decoded, err := battle.DecodeLogicEffect(buildLogicEffectPayload())
	if err != nil {
		t.Fatalf("DecodeLogicEffect failed: %v", err)
	}
	effect, ok := decoded.(*battle.AddSkillCostEffectDAO)
	if !ok {
		t.Fatalf("decoded type = %T, want *battle.AddSkillCostEffectDAO", decoded)
	}
	if effect.Level != 5 || effect.GroupId == nil || *effect.GroupId != "CH0346_Ex01_Effect03" ||
		effect.Category != flatdata.LogicEffectCategoryBuff || effect.Amount != 2500 ||
		effect.CommonVisualHash != 0x12345678 || !effect.CanApplyTSAInteractingCharacter {
		t.Fatalf("unexpected AddSkillCostEffectDAO: %+v", effect)
	}

	rawJSON, marshalErr := json.Marshal(effect)
	if marshalErr != nil {
		t.Fatalf("json.Marshal(AddSkillCostEffectDAO) failed: %v", marshalErr)
	}
	obj := decodeJSONMap(t, rawJSON)
	if obj["$type"] != "AddSkillCostEffectDAO" {
		t.Fatalf("$type = %v, want AddSkillCostEffectDAO", obj["$type"])
	}
	assertJSONInt(t, obj, "Category", int64(csLogicEffectCategoryBuff))
	assertJSONInt(t, obj, "Level", 5)
	assertJSONInt(t, obj, "Amount", 2500)
}

func TestDecodeHealEffectAndBattleStatTypes(t *testing.T) {
	t.Parallel()

	decoded, err := battle.DecodeLogicEffect(buildHealEffectPayload(csFlatDataStatAttackPower))
	if err != nil {
		t.Fatalf("DecodeLogicEffect(HealEffectDAO) failed: %v", err)
	}
	heal, ok := decoded.(*battle.HealEffectDAO)
	if !ok {
		t.Fatalf("decoded type = %T, want *battle.HealEffectDAO", decoded)
	}
	if heal.Category != flatdata.LogicEffectCategoryHeal {
		t.Fatalf("Category = %d, want flatdata.LogicEffectCategoryHeal (%d)", heal.Category, flatdata.LogicEffectCategoryHeal)
	}
	if heal.Amount != 100 || heal.BonusRate != 200 || heal.ExtraStatRate != 300 || !heal.ApplyHealRate {
		t.Fatalf("unexpected HealEffectDAO fields: %+v", heal)
	}
	if heal.ExtraStatSource != battle.ExtraStatType_InvokerMaxHP {
		t.Fatalf("ExtraStatSource = %d, want ExtraStatType_InvokerMaxHP (%d)", heal.ExtraStatSource, battle.ExtraStatType_InvokerMaxHP)
	}
	if heal.BonusSource != flatdata.StatTypeAttackPower {
		t.Fatalf("BonusSource = %d, want flatdata.StatTypeAttackPower (%d)", heal.BonusSource, flatdata.StatTypeAttackPower)
	}

	rawJSON, marshalErr := json.Marshal(heal)
	if marshalErr != nil {
		t.Fatalf("json.Marshal(HealEffectDAO) failed: %v", marshalErr)
	}
	obj := decodeJSONMap(t, rawJSON)
	if obj["$type"] != "HealEffectDAO" {
		t.Fatalf("$type = %v, want HealEffectDAO", obj["$type"])
	}
	assertJSONInt(t, obj, "Category", int64(csLogicEffectCategoryHeal))
	assertJSONInt(t, obj, "BonusSource", int64(csFlatDataStatAttackPower))
	assertJSONInt(t, obj, "ExtraStatSource", int64(csExtraStatInvokerMaxHP))

	// Exercise MoveSpeed=13 on TargetSortRule wire decode and typed comparison.
	r := memorypack.NewReader(buildTargetSortRulePayload(csFlatDataStatMoveSpeed))
	var sortRule battle.TargetSortRule
	if readErr := r.ReadValue(&sortRule); readErr != nil {
		t.Fatalf("ReadValue(TargetSortRule MoveSpeed) failed: %v", readErr)
	}
	if sortRule.SortStat != flatdata.StatTypeMoveSpeed {
		t.Fatalf("SortStat = %d, want flatdata.StatTypeMoveSpeed (%d)", sortRule.SortStat, flatdata.StatTypeMoveSpeed)
	}

	// Exercise HealPower=4 wire decode, typed constant parity, and numeric JSON parity.
	healPowerDecoded, healErr := battle.DecodeLogicEffect(buildHealEffectPayload(csFlatDataStatHealPower))
	if healErr != nil {
		t.Fatalf("DecodeLogicEffect(HealEffectDAO HealPower) failed: %v", healErr)
	}
	healPower, ok := healPowerDecoded.(*battle.HealEffectDAO)
	if !ok {
		t.Fatalf("decoded type = %T, want *battle.HealEffectDAO", healPowerDecoded)
	}
	if healPower.BonusSource != flatdata.StatTypeHealPower {
		t.Fatalf("HealPower BonusSource = %d, want flatdata.StatTypeHealPower (%d)", healPower.BonusSource, flatdata.StatTypeHealPower)
	}
	if int32(flatdata.StatTypeHealPower) != csFlatDataStatHealPower {
		t.Fatalf("flatdata.StatTypeHealPower = %d, want %d", flatdata.StatTypeHealPower, csFlatDataStatHealPower)
	}
	healPowerJSON, hpErr := json.Marshal(healPower)
	if hpErr != nil {
		t.Fatalf("json.Marshal(HealEffectDAO HealPower) failed: %v", hpErr)
	}
	assertJSONInt(t, decodeJSONMap(t, healPowerJSON), "BonusSource", int64(csFlatDataStatHealPower))
}

func TestPreservedUpstreamEnumSpellings(t *testing.T) {
	t.Parallel()

	//nolint:misspell // upstream C# BounceConditionCheckTiming enum spells this identifier Defualt.
	if int32(battle.BounceConditionCheckTiming_Defualt) != csBounceCheckTimingDefualt {
		//nolint:misspell // upstream C# BounceConditionCheckTiming enum spells this identifier Defualt.
		t.Fatalf("BounceConditionCheckTiming_Defualt = %d, want %d", battle.BounceConditionCheckTiming_Defualt, csBounceCheckTimingDefualt)
	}
}

func TestDecodeSkillLogicAndNumericEnumJSON(t *testing.T) {
	t.Parallel()

	decoded, err := battle.DecodeSkillLogic(buildSkillLogicPayload())
	if err != nil {
		t.Fatalf("DecodeSkillLogic failed: %v", err)
	}
	skill, ok := decoded.(*battle.ManualSkillDAO)
	if !ok {
		t.Fatalf("decoded type = %T, want *battle.ManualSkillDAO", decoded)
	}
	if skill.SkillDataKey == nil || *skill.SkillDataKey != "CH0346_Ex01" ||
		skill.ManualSkillType != battle.ManualSkillTypes_StrategyBuff {
		t.Fatalf("unexpected ManualSkillDAO: %+v", skill)
	}

	rawJSON, marshalErr := json.Marshal(skill)
	if marshalErr != nil {
		t.Fatalf("json.Marshal(ManualSkillDAO) failed: %v", marshalErr)
	}
	obj := decodeJSONMap(t, rawJSON)
	if obj["$type"] != "ManualSkillDAO" {
		t.Fatalf("$type = %v, want ManualSkillDAO", obj["$type"])
	}
	assertJSONInt(t, obj, "ManualSkillType", int64(csManualSkillStrategyBuff))
}

func TestDecodeSkillVisual(t *testing.T) {
	t.Parallel()

	visual, err := battle.DecodeSkillVisual(buildSkillVisualPayload(math.Float32bits(1.5)))
	if err != nil {
		t.Fatalf("DecodeSkillVisual failed: %v", err)
	}
	if visual.VisualDataKey == nil || *visual.VisualDataKey != "CH0346_Ex01_Vis" ||
		len(visual.ParticleEffectDatas) != 1 || visual.ParticleEffectDatas[0].Duration != 1.5 ||
		visual.ParticleEffectDatas[0].StartDelay != 0.25 {
		t.Fatalf("unexpected SkillVisualDAO: %+v", visual)
	}
}

func appendTrailingByte(src []byte) []byte {
	out := make([]byte, len(src)+1)
	copy(out, src)
	out[len(src)] = 0xAA
	return out
}

func TestDecodeMalformedEmptyAndUnknownTags(t *testing.T) {
	t.Parallel()

	if _, err := battle.DecodeLogicEffect(nil); err == nil {
		t.Fatal("DecodeLogicEffect(nil) succeeded, want error")
	}
	if _, err := battle.DecodeSkillLogic([]byte{}); err == nil {
		t.Fatal("DecodeSkillLogic(empty) succeeded, want error")
	}
	if _, err := battle.DecodeSkillVisual([]byte{}); err == nil {
		t.Fatal("DecodeSkillVisual(empty) succeeded, want error")
	}
	if _, err := battle.DecodeLogicEffect([]byte{249, 0}); err == nil {
		t.Fatal("DecodeLogicEffect(unknown tag) succeeded, want error")
	}
	if _, err := battle.DecodeSkillLogic([]byte{249, 0}); err == nil {
		t.Fatal("DecodeSkillLogic(unknown tag) succeeded, want error")
	}
}

func TestDecodeMalformedTruncatedAndTrailing(t *testing.T) {
	t.Parallel()

	logicBytes := buildLogicEffectPayload()
	if _, err := battle.DecodeLogicEffect(logicBytes[:len(logicBytes)/2]); err == nil {
		t.Fatal("DecodeLogicEffect(truncated) succeeded, want error")
	}
	skillBytes := buildSkillLogicPayload()
	if _, err := battle.DecodeSkillLogic(skillBytes[:len(skillBytes)/2]); err == nil {
		t.Fatal("DecodeSkillLogic(truncated) succeeded, want error")
	}
	visualBytes := buildSkillVisualPayload(math.Float32bits(1.5))
	if _, err := battle.DecodeSkillVisual(visualBytes[:len(visualBytes)/2]); err == nil {
		t.Fatal("DecodeSkillVisual(truncated) succeeded, want error")
	}

	if _, err := battle.DecodeLogicEffect(appendTrailingByte(logicBytes)); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("DecodeLogicEffect(trailing) err = %v, want trailing-bytes error", err)
	}
	if _, err := battle.DecodeSkillLogic(appendTrailingByte(skillBytes)); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("DecodeSkillLogic(trailing) err = %v, want trailing-bytes error", err)
	}
	if _, err := battle.DecodeSkillVisual(appendTrailingByte(visualBytes)); err == nil || !strings.Contains(err.Error(), "trailing") {
		t.Fatalf("DecodeSkillVisual(trailing) err = %v, want trailing-bytes error", err)
	}
}

func TestDecodeMalformedNonFiniteFloatsAndNullString(t *testing.T) {
	t.Parallel()

	nanPayload := buildSkillVisualPayload(math.Float32bits(float32(math.NaN())))
	if _, err := battle.DecodeSkillVisual(nanPayload); err == nil || !strings.Contains(err.Error(), "non-finite") {
		t.Fatalf("DecodeSkillVisual(NaN) err = %v, want non-finite error", err)
	}

	infPayload := buildSkillVisualPayload(math.Float32bits(float32(math.Inf(1))))
	if _, err := battle.DecodeSkillVisual(infPayload); err == nil || !strings.Contains(err.Error(), "non-finite") {
		t.Fatalf("DecodeSkillVisual(+Inf) err = %v, want non-finite error", err)
	}

	var w wireBuilder
	w.writeByte(8)
	w.writeBool(false)
	w.writeInt32(0)
	w.writeInt32(0)
	w.writeNullString()
	w.writeInt32(0)
	w.writeInt32(0)
	w.writeInt32(0)
	w.writeBool(false)

	r := memorypack.NewReader(w.bytes())
	var got battle.TargetSortRule
	if err := r.ReadValue(&got); err != nil {
		t.Fatalf("ReadValue(TargetSortRule with null string) failed: %v", err)
	}
	if got.SortParameter != nil {
		t.Fatalf("SortParameter = %v, want nil", *got.SortParameter)
	}
}
