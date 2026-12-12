package imaptest

import (
	"reflect"
	"testing"
)

func TestConnectArgsAsSlice(t *testing.T) {
	tests := []struct {
		name string
		args ConnectArgs
		want []string
	}{
		{
			name: "empty leaves defaults to imaptest",
			args: ConnectArgs{},
			want: nil,
		},
		{
			name: "all fields",
			args: ConnectArgs{
				Host:     "127.0.0.1",
				Port:     1143,
				User:     "user%d",
				User2:    "user2",
				Pass:     "secret",
				Mech:     "plain",
				UserFile: "/tmp/users",
			},
			want: []string{
				"host=127.0.0.1",
				"port=1143",
				"user=user%d",
				"user2=user2",
				"pass=secret",
				"mech=plain",
				"userfile=/tmp/users",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.args.AsSlice()
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("AsSlice() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestStateArgsAsSlice(t *testing.T) {
	tests := []struct {
		name string
		args StateArgs
		want []string
	}{
		{
			name: "empty leaves defaults to imaptest",
			args: StateArgs{},
			want: nil,
		},
		{
			name: "disable all",
			args: StateArgs{DisableAll: true},
			want: []string{"-"},
		},
		{
			name: "single probability",
			args: StateArgs{List: Probability(30)},
			want: []string{"list=30"},
		},
		{
			name: "zero probability is emitted",
			args: StateArgs{Expunge: Probability(0)},
			want: []string{"expunge=0"},
		},
		{
			name: "probability with again",
			args: StateArgs{Append: ProbWithAgain(80, 30)},
			want: []string{"append=80,30"},
		},
		{
			name: "explicit zero again is not dropped",
			args: StateArgs{Append: ProbWithAgain(100, 0)},
			want: []string{"append=100,0"},
		},
		{
			name: "disable all then re-enable states",
			args: StateArgs{DisableAll: true, Select: Probability(0), Append: Probability(100)},
			want: []string{"-", "select=0", "append=100"},
		},
		{
			name: "checkpoint state keeps its exclamation mark",
			args: StateArgs{Checkpoint: Probability(10)},
			want: []string{"checkpoint!=10"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.args.AsSlice()
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("AsSlice() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestArgsAsSlice(t *testing.T) {
	tests := []struct {
		name string
		args Args
		want []string
	}{
		{
			name: "empty leaves defaults to imaptest",
			args: Args{},
			want: nil,
		},
		{
			name: "connection fields come first",
			args: Args{
				ConnectArgs: ConnectArgs{Host: "10.0.0.1", Port: 143, User: "u", Pass: "p"},
			},
			want: []string{"host=10.0.0.1", "port=143", "user=u", "pass=p"},
		},
		{
			name: "server and mailbox parameters",
			args: Args{
				HostIP:        "192.0.2.1",
				Mbox:          "/tmp/test.mbox",
				Box:           "testfolder",
				CopyBox:       "copies",
				Msgs:          100,
				RandomMsgSize: 512,
			},
			want: []string{
				"hostip=192.0.2.1",
				"mbox=/tmp/test.mbox",
				"box=testfolder",
				"copybox=copies",
				"msgs=100",
				"random_msg_size=512",
			},
		},
		{
			name: "run control parameters",
			args: Args{
				Clients:                  20,
				Users:                    5,
				Domains:                  2,
				Seed:                     42,
				Checkpoint:               30,
				StalledDisconnectTimeout: 60,
				Secs:                     10,
				Test:                     "/tmp/tests",
				Profile:                  "/tmp/profile.conf",
				Output:                   "/tmp/out.txt",
			},
			want: []string{
				"clients=20",
				"users=5",
				"domains=2",
				"seed=42",
				"checkpoint=30",
				"stalled_disconnect_timeout=60",
				"secs=10",
				"test=/tmp/tests",
				"profile=/tmp/profile.conf",
				"output=/tmp/out.txt",
			},
		},
		{
			name: "secs with final wait",
			args: Args{Secs: 10, FinalWaitSecs: 5},
			want: []string{"secs=10,5"},
		},
		{
			name: "boolean parameters are bare flags",
			args: Args{
				Random:         true,
				NoPipelining:   true,
				NoTracking:     true,
				DisconnectQuit: true,
				ErrorQuit:      true,
				Rawlog:         true,
				OwnMsgs:        true,
				OwnFlags:       true,
				QResync:        true,
				IMAP4Rev2:      true,
			},
			want: []string{
				"random",
				"no_pipelining",
				"no_tracking",
				"disconnect_quit",
				"error_quit",
				"rawlog",
				"own_msgs",
				"own_flags",
				"qresync",
				"imap4rev2",
			},
		},
		{
			name: "ssl",
			args: Args{SSL: true, SSLCAFile: "/tmp/ca.pem"},
			want: []string{"ssl", "ssl_ca_file=/tmp/ca.pem"},
		},
		{
			name: "ssl any-cert",
			args: Args{SSLAnyCert: true},
			want: []string{"ssl=any-cert"},
		},
		{
			name: "states are appended after other parameters",
			args: Args{
				ConnectArgs: ConnectArgs{Host: "h", User: "u"},
				StateArgs:   StateArgs{DisableAll: true, Append: Probability(100)},
			},
			want: []string{"host=h", "user=u", "-", "append=100"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.args.AsSlice()
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("AsSlice() = %v, want %v", got, test.want)
			}
		})
	}
}
