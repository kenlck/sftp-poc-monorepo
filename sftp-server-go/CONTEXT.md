# SFTP Dev Server

A configurable Go SFTP server for local development and integration testing of SFTP clients.

## Language

**Dev Server**:
A locally run SFTP service whose users, credentials, and storage are defined through configuration rather than hardcoded fixtures.
_Avoid_: Test fixture, mock server

**SFTP Client**:
Software (such as a Java library) that connects to this server over the SSH File Transfer Protocol to read, write, and manage files.
_Avoid_: SSH client, FTP client

**User**:
A configured account that may authenticate with a password, an authorized public key, or either method in a given session.
_Avoid_: Account, login, principal

**Authentication**:
Verification of a User's identity via password or public key; only one method is required per connection.
_Avoid_: Auth, credential check, MFA

**Configuration**:
The settings that define listen address, host keys, and Users; loaded from a config file with optional environment variable overrides.
_Avoid_: Settings, env config, profile

**Root Directory**:
The filesystem boundary for a User; all SFTP operations are confined to this directory and cannot escape it.
_Avoid_: Home directory, chroot path, jail

**Host Key**:
The server's SSH identity key, stored at a configurable path; generated automatically on first run if absent, then reused on subsequent starts. Algorithm defaults to Ed25519 and is overridable (e.g. RSA for older clients).
_Avoid_: Server key, SSH fingerprint, TLS cert

**Config File**:
A YAML document that defines server settings and User accounts; the primary source of Configuration.
_Avoid_: Settings file, profile, manifest

**Authorized Key**:
A public key granted to a User for key-based Authentication; specified in the Config File as a file path or inline key string.
_Avoid_: Public key file, SSH key, identity

**Root Directory provisioning**:
On startup, the Dev Server creates each User's Root Directory if it does not already exist.
_Avoid_: Auto-mkdir, directory bootstrap, seed data

**Password**:
A User's secret for password-based Authentication; set inline in the Config File or resolved from an environment variable reference.
_Avoid_: Passphrase, credential, secret

**Config Path**:
The location of the Config File, resolved from a command-line flag, the `SFTP_CONFIG` environment variable, or `./config.yaml` by default.
_Avoid_: Config file path, settings location

**Logging**:
Connection-level records of startup, authentication outcomes, and connect/disconnect events; optional debug mode logs individual SFTP operations.
_Avoid_: Verbose mode, trace logging, audit log

**Listen Address**:
The network address and port the Dev Server binds to; defaults to `:2222` and is overridable via Configuration or environment.
_Avoid_: Bind port, host port, endpoint

**Deployment**:
The Dev Server runs as a local Go binary or inside a Docker container with Configuration and data directories mounted from the host.
_Avoid_: Containerization, packaging, runtime

**Auth Methods**:
The credential types configured for a User; each User must have at least a Password, an Authorized Key, or both, but only one is required to connect.
_Avoid_: Login options, credential types, MFA factors
