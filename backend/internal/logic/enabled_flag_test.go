package logic

import (
	"testing"

	"eiot/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEnabledFlagPersistsFalse 回归测试：模型的 Enabled 字段不得带 default:true，
// 否则 GORM 在 Create 时会跳过零值（false），被数据库默认值覆盖为 true，
// 造成“创建即禁用”的实体实际上处于启用状态（场景/告警规则/数据流转/协议网关）。
func TestEnabledFlagPersistsFalse(t *testing.T) {
	db := setupTestDB(t)

	t.Run("Scene", func(t *testing.T) {
		obj := &model.Scene{HomeID: 1, Name: "夜间模式", Enabled: false}
		require.NoError(t, db.Create(obj).Error)

		var got model.Scene
		require.NoError(t, db.First(&got, obj.ID).Error)
		assert.False(t, got.Enabled, "Scene.Enabled 被数据库默认值覆盖")
	})

	t.Run("AlertRule", func(t *testing.T) {
		obj := &model.AlertRule{ProductID: 1, Property: "temp", Operator: ">", Threshold: "30", Enabled: false}
		require.NoError(t, db.Create(obj).Error)

		var got model.AlertRule
		require.NoError(t, db.First(&got, obj.ID).Error)
		assert.False(t, got.Enabled, "AlertRule.Enabled 被数据库默认值覆盖")
	})

	t.Run("DataFlow", func(t *testing.T) {
		obj := &model.DataFlow{Name: "禁用流转", Enabled: false}
		require.NoError(t, db.Create(obj).Error)

		var got model.DataFlow
		require.NoError(t, db.First(&got, obj.ID).Error)
		assert.False(t, got.Enabled, "DataFlow.Enabled 被数据库默认值覆盖")
	})

	t.Run("ProtocolGateway", func(t *testing.T) {
		obj := &model.ProtocolGateway{Name: "禁用网关", Enabled: false}
		require.NoError(t, db.Create(obj).Error)

		var got model.ProtocolGateway
		require.NoError(t, db.First(&got, obj.ID).Error)
		assert.False(t, got.Enabled, "ProtocolGateway.Enabled 被数据库默认值覆盖")
	})
}

// TestCreateSetsEnabledTrue 确认各创建入口显式置为启用，不受字段默认值调整影响。
func TestCreateSetsEnabledTrue(t *testing.T) {
	setupTestDB(t)

	rule, err := CreateRule("夜间开灯", "", "auto", RuleTrigger{Type: "device_property"}, nil, 1)
	require.NoError(t, err)
	assert.True(t, rule.Enabled)

	alert, err := CreateAlertRule(1, "", "temp", ">", "30", "message", "", 1)
	require.NoError(t, err)
	assert.True(t, alert.Enabled)

	flow, err := CreateDataFlow("流转规则", "", "sql", "topic", "dev/+/up", "select 1", "republish", "dev/1/out", "{}", 1)
	require.NoError(t, err)
	assert.True(t, flow.Enabled)

	gw, err := CreateProtocolGateway("Modbus 网关", "modbus", "0.0.0.0", 502, "{}", 1)
	require.NoError(t, err)
	assert.True(t, gw.Enabled)
}