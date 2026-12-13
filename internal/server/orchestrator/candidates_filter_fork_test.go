// 职责: 守护多目标别名过滤的 fork 钩子：上游逐条模型门槛必须作用于别名的每个目标，而不是只看第一条。
// 关联文件:
//   internal/server/orchestrator/candidates.go
//   internal/server/orchestrator/select_endpoints.go
// 注意事项:
//   该钩子在合并冲突中易被静默冲掉；若它丢失，多目标别名的第二个及之后目标会绕过
//   RealtimeOnly 渠道与 OpenAI 翻译模型的排除规则。

package orchestrator

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/looplj/axonhub/internal/ent"
	"github.com/looplj/axonhub/internal/ent/channel"
	"github.com/looplj/axonhub/internal/objects"
	"github.com/looplj/axonhub/internal/server/biz"
	"github.com/looplj/axonhub/llm"
	openairt "github.com/looplj/axonhub/llm/transformer/openai/realtime"
)

func filterTestChannel(typeName channel.Type, realtimeEnabled bool) *biz.Channel {
	settings := &objects.ChannelSettings{}
	if realtimeEnabled {
		settings.Realtime = &objects.ChannelRealtimeConfig{Enabled: true}
	}

	return &biz.Channel{Channel: &ent.Channel{Type: typeName, Settings: settings}}
}

// TestFilterChannelModelsForRequest_FiltersEveryAliasTarget pins the fork hook:
// upstream's gate looked at only the first entry of a model; custom multi-target
// aliases must apply it to every target.
func TestFilterChannelModelsForRequest_FiltersEveryAliasTarget(t *testing.T) {
	plain := biz.ChannelModelEntry{RequestModel: "alias", ActualModel: "gpt-4o"}
	translation := biz.ChannelModelEntry{RequestModel: "alias", ActualModel: openairt.TranslationModel}

	t.Run("drops the translation target but keeps the plain target on an openai channel", func(t *testing.T) {
		ch := filterTestChannel(channel.TypeOpenai, false)
		got := filterChannelModelsForRequest(ch, []biz.ChannelModelEntry{plain, translation}, llm.RequestTypeChat)
		require.Equal(t, []biz.ChannelModelEntry{plain}, got)
	})

	t.Run("drops the translation target even when it comes first", func(t *testing.T) {
		ch := filterTestChannel(channel.TypeOpenai, false)
		got := filterChannelModelsForRequest(ch, []biz.ChannelModelEntry{translation, plain}, llm.RequestTypeChat)
		require.Equal(t, []biz.ChannelModelEntry{plain}, got)
	})

	t.Run("keeps the translation target on a non-openai channel", func(t *testing.T) {
		ch := filterTestChannel(channel.TypeGroq, false)
		got := filterChannelModelsForRequest(ch, []biz.ChannelModelEntry{translation, plain}, llm.RequestTypeChat)
		require.Len(t, got, 2)
	})

	t.Run("drops every target on a realtime-only channel for ordinary requests", func(t *testing.T) {
		ch := filterTestChannel(channel.TypeOpenai, true)
		got := filterChannelModelsForRequest(ch, []biz.ChannelModelEntry{plain}, llm.RequestTypeChat)
		require.Empty(t, got)
	})

	t.Run("keeps every target for realtime requests", func(t *testing.T) {
		ch := filterTestChannel(channel.TypeOpenai, true)
		entries := []biz.ChannelModelEntry{translation, plain}
		got := filterChannelModelsForRequest(ch, entries, llm.RequestTypeRealtime)
		require.Equal(t, entries, got)
	})

	t.Run("empty input stays empty", func(t *testing.T) {
		ch := filterTestChannel(channel.TypeOpenai, false)
		require.Empty(t, filterChannelModelsForRequest(ch, nil, llm.RequestTypeChat))
	})
}
