package server

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"

	"github.com/gliderlabs/ssh"
	"github.com/ken/sftp-server-go/internal/auth"
	"github.com/ken/sftp-server-go/internal/config"
	"github.com/ken/sftp-server-go/internal/hostkey"
	"github.com/ken/sftp-server-go/internal/logging"
	pkgsftp "github.com/pkg/sftp"
)

type Server struct {
	cfg    *config.Config
	auth   *auth.Authenticator
	srv    *ssh.Server
	logger *logging.Logger
}

func New(cfg *config.Config, logger *logging.Logger) (*Server, error) {
	if logger == nil {
		logger = logging.New(false)
	}
	if err := provisionRootDirs(cfg); err != nil {
		return nil, err
	}

	signer, err := hostkey.LoadOrGenerate(cfg.HostKey.Path, cfg.HostKey.Algorithm)
	if err != nil {
		return nil, fmt.Errorf("host key: %w", err)
	}

	authenticator, err := auth.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	s := &Server{cfg: cfg, auth: authenticator, logger: logger}

	s.srv = &ssh.Server{
		Addr: cfg.Listen,
		PasswordHandler: func(ctx ssh.Context, password string) bool {
			if !authenticator.HasUser(ctx.User()) {
				logger.AuthFailure(ctx.User(), "unknown user")
				return false
			}
			if authenticator.Password(ctx.User(), []byte(password)) {
				return true
			}
			logger.AuthFailure(ctx.User(), "invalid password")
			return false
		},
		PublicKeyHandler: func(ctx ssh.Context, key ssh.PublicKey) bool {
			if !authenticator.HasUser(ctx.User()) {
				logger.AuthFailure(ctx.User(), "unknown user")
				return false
			}
			if authenticator.PublicKey(ctx.User(), key) {
				return true
			}
			logger.AuthFailure(ctx.User(), "invalid public key")
			return false
		},
		SubsystemHandlers: map[string]ssh.SubsystemHandler{
			"sftp": s.handleSFTP,
		},
	}
	s.srv.AddHostKey(signer)

	return s, nil
}

func provisionRootDirs(cfg *config.Config) error {
	for _, u := range cfg.Users {
		if err := os.MkdirAll(u.RootDir, 0755); err != nil {
			return fmt.Errorf("create root dir for %q: %w", u.Username, err)
		}
	}
	return nil
}

func (s *Server) ListenAndServe() error {
	return s.srv.ListenAndServe()
}

func (s *Server) Serve(ln net.Listener) error {
	return s.srv.Serve(ln)
}

func (s *Server) Close() error {
	return s.srv.Close()
}

func (s *Server) handleSFTP(sess ssh.Session) {
	user, err := s.auth.Lookup(sess.User())
	if err != nil {
		return
	}
	s.logger.Connect(user.Username, "authenticated")
	defer s.logger.Disconnect(user.Username)

	root := user.RootDir
	logSFTP := func(op, path string) {
		s.logger.SFTP(user.Username, op, path)
	}

	handler := pkgsftp.Handlers{
		FileGet:  rootedFileReader{root: root, log: logSFTP},
		FilePut:  rootedFileWriter{root: root, log: logSFTP},
		FileList: rootedLister{root: root, log: logSFTP},
		FileCmd:  rootedFileCmder{root: root, log: logSFTP},
	}

	server := pkgsftp.NewRequestServer(sess, pkgsftp.Handlers{
		FileGet:  handler.FileGet,
		FilePut:  handler.FilePut,
		FileList: handler.FileList,
		FileCmd:  handler.FileCmd,
	})
	if err := server.Serve(); err == io.EOF {
		_ = server.Close()
		return
	} else if err != nil {
		_ = server.Close()
		return
	}
	_ = server.Close()
}

type rootedLister struct {
	root string
	log  func(op, path string)
}

func (l rootedLister) Fileread(r *pkgsftp.Request) (io.ReaderAt, error) {
	return nil, pkgsftp.ErrSSHFxOpUnsupported
}

func (l rootedLister) Filewrite(r *pkgsftp.Request) (io.WriterAt, error) {
	return nil, pkgsftp.ErrSSHFxOpUnsupported
}

func (l rootedLister) Filelist(r *pkgsftp.Request) (pkgsftp.ListerAt, error) {
	if l.log != nil {
		l.log(r.Method, r.Filepath)
	}
	path, err := resolveRootPath(l.root, r.Filepath)
	if err != nil {
		return nil, err
	}
	if r.Method == "Stat" || r.Method == "Lstat" {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		return listerAt([]os.FileInfo{info}), nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	infos := make([]os.FileInfo, 0, len(entries))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return listerAt(infos), nil
}

type rootedFileReader struct {
	root string
	log  func(op, path string)
}

func (r rootedFileReader) Fileread(req *pkgsftp.Request) (io.ReaderAt, error) {
	if r.log != nil {
		r.log("READ", req.Filepath)
	}
	path, err := resolveRootPath(r.root, req.Filepath)
	if err != nil {
		return nil, err
	}
	return os.Open(path)
}

func (r rootedFileReader) Filewrite(req *pkgsftp.Request) (io.WriterAt, error) {
	return nil, pkgsftp.ErrSSHFxOpUnsupported
}

func (r rootedFileReader) Filelist(req *pkgsftp.Request) (pkgsftp.ListerAt, error) {
	return nil, pkgsftp.ErrSSHFxOpUnsupported
}

type rootedFileWriter struct {
	root string
	log  func(op, path string)
}

func (w rootedFileWriter) Fileread(req *pkgsftp.Request) (io.ReaderAt, error) {
	return nil, pkgsftp.ErrSSHFxOpUnsupported
}

func (w rootedFileWriter) Filewrite(req *pkgsftp.Request) (io.WriterAt, error) {
	if w.log != nil {
		w.log("WRITE", req.Filepath)
	}
	path, err := resolveRootPath(w.root, req.Filepath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
}

func (w rootedFileWriter) Filelist(req *pkgsftp.Request) (pkgsftp.ListerAt, error) {
	return nil, pkgsftp.ErrSSHFxOpUnsupported
}

type rootedFileCmder struct {
	root string
	log  func(op, path string)
}

func (c rootedFileCmder) Filecmd(r *pkgsftp.Request) error {
	if c.log != nil {
		c.log(r.Method, r.Filepath)
	}
	switch r.Method {
	case "Mkdir":
		path, err := resolveRootPath(c.root, r.Filepath)
		if err != nil {
			return err
		}
		return os.Mkdir(path, 0755)
	case "Remove":
		path, err := resolveRootPath(c.root, r.Filepath)
		if err != nil {
			return err
		}
		return os.Remove(path)
	case "Rmdir":
		path, err := resolveRootPath(c.root, r.Filepath)
		if err != nil {
			return err
		}
		return os.Remove(path)
	case "Rename":
		oldPath, err := resolveRootPath(c.root, r.Filepath)
		if err != nil {
			return err
		}
		newPath, err := resolveRootPath(c.root, r.Target)
		if err != nil {
			return err
		}
		return os.Rename(oldPath, newPath)
	default:
		return pkgsftp.ErrSSHFxOpUnsupported
	}
}

func resolveRootPath(root, reqPath string) (string, error) {
	if reqPath == "" || reqPath == "." || reqPath == "/" {
		return root, nil
	}
	if filepath.IsAbs(reqPath) {
		reqPath = strings.TrimPrefix(reqPath, string(os.PathSeparator))
		if reqPath == "" {
			return root, nil
		}
	}
	clean := filepath.Clean(reqPath)
	abs := filepath.Join(root, clean)
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path escapes root directory")
	}
	return abs, nil
}

// ResolveRootPathForTest exposes path resolution for unit tests.
func ResolveRootPathForTest(root, reqPath string) (string, error) {
	return resolveRootPath(root, reqPath)
}

type listerAt []os.FileInfo

func (l listerAt) ListAt(f []os.FileInfo, offset int64) (int, error) {
	if offset >= int64(len(l)) {
		return 0, io.EOF
	}
	n := copy(f, l[offset:])
	if int(offset)+n >= len(l) {
		return n, io.EOF
	}
	return n, nil
}
