go-imaptest
=============

>Wrapper to run imaptest inside Go testing toolchain.

Specifically:
* Running stress tests with time limit.
* Running scripted tests from a provided directory.

How-to
--------

1. Write `FuncProvideServer` implementation that provisions a running IMAP server 
on a random TCP port on localhost.
2. Provision a directory containing scripted tests.
3. Install imaptest somewhere (looked up in PATH by default).
4. Call `RunScriptedDir`.

