Installation **foulpapers**
============================

**foulpapers** A terminal application for writing novels, novellas, screenplays, audio plays, stage scripts and non-fiction, with an editorial assistant that annotates and does not author.

Quick install with curl or irm
------------------------------

There is an experimental installer.sh script that can be run with the following command to install latest stable release. This may work for macOS, Linux and if you’re using Windows with the Unix subsystem. This would be run from your shell (e.g. Terminal on macOS).

~~~shell
curl https://rsdoiel.github.io/foulpapers/installer.sh | sh
~~~

This will install the programs included in foulpapers in your `$HOME/bin` directory.

If you are running Windows 10 or 11 use the Powershell command below.

~~~ps1
irm https://rsdoiel.github.io/foulpapers/installer.ps1 | iex
~~~

### If you are running macOS or Windows

You may get security warnings if you are using macOS or Windows. See the notes for the specific operating system you’re using to fix issues.

- [INSTALL_NOTES_macOS.md](INSTALL_NOTES_macOS.md)
- [INSTALL_NOTES_Windows.md](INSTALL_NOTES_Windows.md)

Installing from source
----------------------

### Required software

- Go >= 1.27.5
- hunspell and a dictionary, optional, for the spelling check

### Steps

1. git clone https://github.com/rsdoiel/foulpapers
2. Change directory into the `foulpapers` directory
3. Make to build, test and install

~~~shell
git clone https://github.com/rsdoiel/foulpapers
cd foulpapers
make
make test
make install
~~~

