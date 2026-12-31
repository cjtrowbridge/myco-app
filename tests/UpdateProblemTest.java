package org.ebe.host;

import java.io.IOException;
import java.net.SocketTimeoutException;
import java.net.UnknownHostException;
import javax.net.ssl.SSLException;

public class UpdateProblemTest {
    private static void expect(Exception error, String detail) {
        String message = UpdateProblem.explain(error, "reading the installed APK");
        if (!message.contains(detail) || message.contains("private-path"))
            throw new AssertionError(message);
    }

    private static void rejected(long bytes, int limit, String detail) {
        try { UpdateProblem.checkSize(bytes, limit); }
        catch (UpdateProblem e) { expect(e, detail); return; }
        throw new AssertionError("Accepted " + bytes);
    }

    public static void main(String[] args) throws Exception {
        int speech = 74635081;
        rejected(speech, 64 << 20, "64 MiB limit (71.18 MiB)");
        UpdateProblem.checkSize(speech, UpdateProblem.LIMIT);
        UpdateProblem.checkSize(100 << 20, UpdateProblem.LIMIT);
        rejected((100 << 20) + 1, UpdateProblem.LIMIT, "100 MiB limit");
        UpdateProblem.checkResponse(200);
        for (int code : new int[]{302, 403, 404, 429, 503}) {
            try { UpdateProblem.checkResponse(code); }
            catch (UpdateProblem e) { expect(e, "HTTP " + code); continue; }
            throw new AssertionError("Accepted HTTP " + code);
        }
        expect(new UnknownHostException(), "DNS");
        expect(new SocketTimeoutException(), "timed out");
        expect(new SSLException("private-path"), "Secure connection");
        expect(new IOException("private-path"), "reading the installed APK");
    }
}
