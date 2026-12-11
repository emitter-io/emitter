/**********************************************************************************
* Copyright (c) 2009-2019 Misakai Ltd.
* This program is free software: you can redistribute it and/or modify it under the
* terms of the GNU Affero General Public License as published by the  Free Software
* Foundation, either version 3 of the License, or(at your option) any later version.
*
* This program is distributed  in the hope that it  will be useful, but WITHOUT ANY
* WARRANTY;  without even  the implied warranty of MERCHANTABILITY or FITNESS FOR A
* PARTICULAR PURPOSE.  See the GNU Affero General Public License  for  more details.
*
* You should have  received a copy  of the  GNU Affero General Public License along
* with this program. If not, see<http://www.gnu.org/licenses/>.
************************************************************************************/

package broker

import (
	"io"
	"testing"

	"github.com/emitter-io/emitter/internal/config"
	"github.com/emitter-io/emitter/internal/errors"
	"github.com/emitter-io/emitter/internal/event"
	"github.com/emitter-io/emitter/internal/message"
	netmock "github.com/emitter-io/emitter/internal/network/mock"
	"github.com/emitter-io/emitter/internal/network/mqtt"
	"github.com/emitter-io/emitter/internal/security/license"
	"github.com/emitter-io/emitter/internal/service/cluster"
	"github.com/emitter-io/stats"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestConn() (pipe *netmock.Conn, conn *Conn) {
	license, _ := license.Parse(testLicense)
	s := &Service{
		subscriptions: message.NewTrie(),
		License:       license,
		measurer:      stats.NewNoop(),
	}

	pipe = netmock.NewConn()
	conn = s.newConn(pipe.Client, 0)
	return
}

func TestNotifyError(t *testing.T) {
	pipe, conn := newTestConn()
	assert.NotNil(t, pipe)

	go func() {
		conn.notifyError(errors.ErrUnauthorized, 1)
		conn.Close()
	}()

	b, err := io.ReadAll(pipe.Server)
	assert.Contains(t, string(b), errors.ErrUnauthorized.Message)
	assert.NoError(t, err)
}

func TestCloseRemovesClusterConnection(t *testing.T) {
	pipe, conn := newTestConn()
	defer pipe.Client.Close()
	defer pipe.Server.Close()

	swarm := cluster.NewSwarm(&config.ClusterConfig{
		NodeName:      "00:00:00:00:00:01",
		ListenAddr:    ":4000",
		AdvertiseAddr: ":4001",
		Directory:     t.TempDir(),
	})
	defer swarm.Close()
	conn.service.cluster = swarm

	hasConnection := func() bool {
		state, err := event.DecodeState(swarm.Gossip().Encode()[0])
		require.NoError(t, err)
		return state.Has(conn.connect)
	}

	require.True(t, conn.onConnect(&mqtt.Connect{}))
	require.True(t, hasConnection())
	assert.NoError(t, conn.Close())
	assert.False(t, hasConnection())
}
