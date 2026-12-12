package imaptest

import "strconv"

// ConnectArgs holds imaptest parameters that control how clients connect and
// authenticate. Fields left at their zero value are omitted from the command
// line, so imaptest's built-in defaults apply.
type ConnectArgs struct {
	// Host is the host name or IP address to connect to.
	// Empty leaves imaptest's default (127.0.0.1).
	Host string
	// Port is the port to connect to. Zero leaves imaptest's default (143).
	Port int
	// User is the username template. It may contain up to two %d
	// substitutions filled with random user/domain numbers.
	User string
	// User2 is the second username template, available to scripted tests as
	// $user2.
	User2 string
	// Pass is the password used for all users.
	Pass string
	// Mech is the SASL authentication mechanism.
	Mech string
	// UserFile is a file with usernames, one per line, optionally in
	// username:password format.
	UserFile string
}

// AsSlice returns imaptest command line parameters for the fields that are set.
func (a *ConnectArgs) AsSlice() []string {
	var s argSet
	s.str("host", a.Host)
	s.num("port", a.Port)
	s.str("user", a.User)
	s.str("user2", a.User2)
	s.str("pass", a.Pass)
	s.str("mech", a.Mech)
	s.str("userfile", a.UserFile)

	return s
}

// StateProb is the probability, in percent, of imaptest running a
// stress-test state on a client iteration. Build values with Probability or
// ProbWithAgain.
type StateProb struct {
	percent  int
	again    int
	hasAgain bool
}

// Probability returns a state probability without the secondary probability.
func Probability(percent int) *StateProb {
	return &StateProb{percent: percent}
}

// ProbWithAgain returns a state probability with the secondary probability,
// which controls command continuation, e.g. how often APPEND continues with
// another message using MULTIAPPEND.
func ProbWithAgain(percent, again int) *StateProb {
	return &StateProb{percent: percent, again: again, hasAgain: true}
}

func (p *StateProb) value() string {
	if p.hasAgain {
		return strconv.Itoa(p.percent) + "," + strconv.Itoa(p.again)
	}
	return strconv.Itoa(p.percent)
}

// StateArgs holds probabilities of the imaptest stress-test states. A nil
// field leaves the state at imaptest's default probability.
type StateArgs struct {
	// DisableAll emits "-", which sets every state probability to zero except
	// LOGIN, LOGOUT and SELECT. Explicit state fields are applied after it, so
	// they can re-enable individual states.
	DisableAll bool

	Authenticate *StateProb
	Login        *StateProb
	Compress     *StateProb
	List         *StateProb
	MCreate      *StateProb
	MDelete      *StateProb
	MSubs        *StateProb
	Status       *StateProb
	Select       *StateProb
	UIDFetch     *StateProb
	Fetch        *StateProb
	Fetch2       *StateProb
	Search       *StateProb
	Sort         *StateProb
	Thread       *StateProb
	Copy         *StateProb
	Move         *StateProb
	Store        *StateProb
	Delete       *StateProb
	Expunge      *StateProb
	Append       *StateProb
	Noop         *StateProb
	Idle         *StateProb
	Check        *StateProb
	Logout       *StateProb
	Disconnect   *StateProb
	Delay        *StateProb
	Checkpoint   *StateProb
}

// AsSlice returns imaptest command line parameters for the states that are
// set.
func (a *StateArgs) AsSlice() []string {
	var s argSet
	s.flag("-", a.DisableAll)
	s.state("authenticate", a.Authenticate)
	s.state("login", a.Login)
	s.state("compress", a.Compress)
	s.state("list", a.List)
	s.state("mcreate", a.MCreate)
	s.state("mdelete", a.MDelete)
	s.state("msubs", a.MSubs)
	s.state("status", a.Status)
	s.state("select", a.Select)
	s.state("uidfetch", a.UIDFetch)
	s.state("fetch", a.Fetch)
	s.state("fetch2", a.Fetch2)
	s.state("search", a.Search)
	s.state("sort", a.Sort)
	s.state("thread", a.Thread)
	s.state("copy", a.Copy)
	s.state("move", a.Move)
	s.state("store", a.Store)
	s.state("delete", a.Delete)
	s.state("expunge", a.Expunge)
	s.state("append", a.Append)
	s.state("noop", a.Noop)
	s.state("idle", a.Idle)
	s.state("check", a.Check)
	s.state("logout", a.Logout)
	s.state("disconnect", a.Disconnect)
	s.state("delay", a.Delay)
	s.state("checkpoint!", a.Checkpoint)

	return s
}

// Args holds imaptest parameters outside of connection setup and state
// probabilities. Fields left at their zero value are omitted from the command
// line, so imaptest's built-in defaults apply.
type Args struct {
	ConnectArgs

	// HostIP overrides the IP address that Host resolves to.
	HostIP string

	// Mbox is a path to the mbox file messages are appended from.
	Mbox string
	// Box is the mailbox used for testing. Empty leaves imaptest's default
	// (INBOX, or "imaptest" in scripted test mode).
	Box string
	// CopyBox is the destination mailbox for COPY.
	CopyBox string
	// Msgs is the target number of messages in the mailbox.
	Msgs int
	// RandomMsgSize makes imaptest generate random messages of this many bytes
	// instead of reading them from Mbox.
	RandomMsgSize int

	// Clients is the number of simultaneous client connections.
	Clients int
	// Users is the upper limit for the user number substitution in templates.
	Users int
	// Domains is the upper limit for the domain number substitution in
	// templates.
	Domains int
	// Seed makes the random command sequence reproducible.
	Seed int
	// Checkpoint is the interval, in seconds, between checkpoints.
	Checkpoint int
	// StalledDisconnectTimeout disconnects clients stalled for this many
	// seconds.
	StalledDisconnectTimeout int
	// Secs is how long, in seconds, imaptest runs before exiting.
	Secs int
	// FinalWaitSecs is how long clients are given to disconnect after Secs.
	// Zero omits it and keeps imaptest's default.
	FinalWaitSecs int
	// Test runs the scripted tests from this directory instead of stress
	// testing.
	Test string
	// Profile uses configuration from this profile file.
	Profile string
	// Output writes results to this file instead of stdout.
	Output string

	// Random switches between states randomly instead of going through them
	// consecutively.
	Random bool
	// NoPipelining disables sending multiple commands at once.
	NoPipelining bool
	// NoTracking disables IMAP state tracking.
	NoTracking bool
	// DisconnectQuit quits if any client gets disconnected.
	DisconnectQuit bool
	// ErrorQuit quits on the first error.
	ErrorQuit bool
	// Rawlog writes rawlog.* files for all connections.
	Rawlog bool
	// OwnMsgs assigns an owner client for each message.
	OwnMsgs bool
	// OwnFlags assigns an owner client for each flag and keyword.
	OwnFlags bool
	// QResync enables the QRESYNC IMAP extension.
	QResync bool
	// IMAP4Rev2 enables IMAP4rev2 (and QRESYNC).
	IMAP4Rev2 bool

	// SSL activates SSL/TLS.
	SSL bool
	// SSLAnyCert activates SSL/TLS while allowing invalid certificates.
	SSLAnyCert bool
	// SSLCAFile loads CA certificates from this file.
	SSLCAFile string

	StateArgs
}

// AsSlice returns imaptest command line parameters for the fields that are set.
func (a *Args) AsSlice() []string {
	s := argSet(a.ConnectArgs.AsSlice())

	s.str("hostip", a.HostIP)

	s.str("mbox", a.Mbox)
	s.str("box", a.Box)
	s.str("copybox", a.CopyBox)
	s.num("msgs", a.Msgs)
	s.num("random_msg_size", a.RandomMsgSize)

	s.num("clients", a.Clients)
	s.num("users", a.Users)
	s.num("domains", a.Domains)
	s.num("seed", a.Seed)
	s.num("checkpoint", a.Checkpoint)
	s.num("stalled_disconnect_timeout", a.StalledDisconnectTimeout)
	s.str("secs", a.secsArg())
	s.str("test", a.Test)
	s.str("profile", a.Profile)
	s.str("output", a.Output)

	s.flag("random", a.Random)
	s.flag("no_pipelining", a.NoPipelining)
	s.flag("no_tracking", a.NoTracking)
	s.flag("disconnect_quit", a.DisconnectQuit)
	s.flag("error_quit", a.ErrorQuit)
	s.flag("rawlog", a.Rawlog)
	s.flag("own_msgs", a.OwnMsgs)
	s.flag("own_flags", a.OwnFlags)
	s.flag("qresync", a.QResync)
	s.flag("imap4rev2", a.IMAP4Rev2)

	if a.SSLAnyCert {
		s.str("ssl", "any-cert")
	} else {
		s.flag("ssl", a.SSL)
	}
	s.str("ssl_ca_file", a.SSLCAFile)

	return append(s, a.StateArgs.AsSlice()...)
}

func (a *Args) secsArg() string {
	if a.Secs == 0 {
		return ""
	}
	if a.FinalWaitSecs == 0 {
		return strconv.Itoa(a.Secs)
	}
	return strconv.Itoa(a.Secs) + "," + strconv.Itoa(a.FinalWaitSecs)
}

// argSet builds imaptest's parameter list. Parameters left at their zero value
// are skipped so that unset fields keep imaptest's defaults.
type argSet []string

func (s *argSet) add(param string) {
	*s = append(*s, param)
}

func (s *argSet) str(name, value string) {
	if value != "" {
		s.add(name + "=" + value)
	}
}

func (s *argSet) num(name string, value int) {
	if value != 0 {
		s.add(name + "=" + strconv.Itoa(value))
	}
}

// flag appends a bare parameter, which is how imaptest spells its boolean
// settings.
func (s *argSet) flag(name string, enabled bool) {
	if enabled {
		s.add(name)
	}
}

func (s *argSet) state(name string, p *StateProb) {
	if p != nil {
		s.str(name, p.value())
	}
}
