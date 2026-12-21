package deploy

import (
	"errors"
	"strings"
	"testing"
)

func TestCommandFailureIncludesOutputDetails(t *testing.T) {
	err := commandFailure("执行后置命令", "mooring@192.168.0.10:22", "sudo -n /bin/mv /tmp/allpptu.tech.pem /etc/nginx/certs && sudo -n /usr/sbin/nginx -t", "some stdout\n", "sudo: a password is required\n", errors.New("Process exited with status 1"))
	msg := err.Error()
	for _, want := range []string{
		"执行后置命令失败: Process exited with status 1",
		"SSH服务器: mooring@192.168.0.10:22",
		"执行命令: sudo -n /bin/mv /tmp/allpptu.tech.pem /etc/nginx/certs && sudo -n /usr/sbin/nginx -t",
		"命令输出(stdout):\nsome stdout",
		"命令错误(stderr):\nsudo: a password is required",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("error missing %q, got:\n%s", want, msg)
		}
	}
}

func TestCommandFailureNoOutput(t *testing.T) {
	err := commandFailure("执行前置命令", "mooring@host:22", "true", "", "  \n", errors.New("Process exited with status 2"))
	if !strings.Contains(err.Error(), "命令无输出") {
		t.Fatalf("expected no-output note, got: %s", err)
	}
}
