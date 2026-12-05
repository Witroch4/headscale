package hscontrol

import (
	"context"
	"testing"

	"github.com/juanfont/headscale/hscontrol/types/change"
	"github.com/stretchr/testify/require"
	"tailscale.com/tailcfg"
	"tailscale.com/types/key"
)

// TestMapRequestRecordsNodeCapVer guards the backport of juanfont/headscale#3724:
// every MapRequest stores the node's OWN capability version, which peers then
// receive as tailcfg.Node.Cap. Before the fix peers got the viewer's capver, so a
// Tailscale 1.106 client believed every peer supported the hybrid post-quantum
// WireGuard handshake and could never handshake with peers on 1.104 or older.
func TestMapRequestRecordsNodeCapVer(t *testing.T) {
	t.Parallel()

	app := createTestApp(t)

	user := app.state.CreateUserForTest("capver-user")
	pak, err := app.state.CreatePreAuthKey(user.TypedID(), true, false, nil, nil)
	require.NoError(t, err)

	nodeKey := key.NewNode()
	resp, err := app.handleRegister(context.Background(), tailcfg.RegisterRequest{
		Auth:     &tailcfg.RegisterResponseAuth{AuthKey: pak.Key},
		NodeKey:  nodeKey.Public(),
		Hostinfo: &tailcfg.Hostinfo{Hostname: "old-client"},
	}, key.NewMachine().Public())
	require.NoError(t, err)
	require.True(t, resp.MachineAuthorized)

	node, ok := app.state.GetNodeByNodeKey(nodeKey.Public())
	require.True(t, ok)
	require.Equal(t, tailcfg.CapabilityVersion(0), node.CapVer(),
		"no MapRequest yet: peers must read the node as supporting nothing new")

	mapReq := func(v tailcfg.CapabilityVersion) tailcfg.MapRequest {
		return tailcfg.MapRequest{
			Version:  v,
			NodeKey:  nodeKey.Public(),
			DiscoKey: node.DiscoKey(),
			Hostinfo: &tailcfg.Hostinfo{Hostname: "old-client"},
		}
	}

	// First MapRequest from a 1.98-era client (capver 122).
	c, err := app.state.UpdateNodeFromMapRequest(node.ID(), mapReq(122))
	require.NoError(t, err)

	node, ok = app.state.GetNodeByNodeKey(nodeKey.Public())
	require.True(t, ok)
	require.Equal(t, tailcfg.CapabilityVersion(122), node.CapVer())
	require.Equal(t, change.NodeAdded(node.ID()), c,
		"a capver change must resend the whole node so peers see the new Cap")

	// Same version again: nothing new to tell the peers about the capver.
	_, err = app.state.UpdateNodeFromMapRequest(node.ID(), mapReq(122))
	require.NoError(t, err)

	// The client upgrades to Tailscale 1.106 (capver 152).
	c, err = app.state.UpdateNodeFromMapRequest(node.ID(), mapReq(152))
	require.NoError(t, err)

	node, ok = app.state.GetNodeByNodeKey(nodeKey.Public())
	require.True(t, ok)
	require.Equal(t, tailcfg.CapabilityVersion(152), node.CapVer())
	require.Equal(t, change.NodeAdded(node.ID()), c)
}
