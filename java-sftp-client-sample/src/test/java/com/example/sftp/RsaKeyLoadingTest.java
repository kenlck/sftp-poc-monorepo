package com.example.sftp;

import org.apache.sshd.common.NamedResource;
import org.apache.sshd.common.config.keys.FilePasswordProvider;
import org.apache.sshd.common.util.io.resource.PathResource;
import org.apache.sshd.common.util.security.SecurityUtils;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.KeyPair;
import java.util.ArrayList;
import java.util.List;

import static org.assertj.core.api.Assertions.assertThat;

class RsaKeyLoadingTest {

    @Test
    void shouldLoadOpenSshRsaPrivateKey(@TempDir Path tempDir) throws Exception {
        Path keyPath = tempDir.resolve("alice_rsa");
        Process process = new ProcessBuilder(
                "ssh-keygen", "-t", "rsa", "-b", "4096", "-f", keyPath.toString(), "-C", "test@sftp", "-N", "")
                .redirectErrorStream(true)
                .start();

        assertThat(process.waitFor()).isZero();

        NamedResource resource = new PathResource(keyPath);

        List<KeyPair> keyPairs = new ArrayList<>();
        try (InputStream inputStream = Files.newInputStream(keyPath)) {
            for (KeyPair keyPair : SecurityUtils.loadKeyPairIdentities(
                    null,
                    resource,
                    inputStream,
                    FilePasswordProvider.EMPTY)) {
                keyPairs.add(keyPair);
            }
        }

        assertThat(keyPairs).hasSize(1);
        assertThat(keyPairs.getFirst().getPrivate().getAlgorithm()).isEqualToIgnoringCase("RSA");
    }
}
