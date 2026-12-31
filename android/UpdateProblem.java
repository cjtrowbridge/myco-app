package org.ebe.host;

import java.io.IOException;
import java.net.*;
import java.util.Locale;
import javax.net.ssl.SSLException;

// Only messages constructed here or at a known check are safe for display.
final class UpdateProblem extends IOException {
    static final int LIMIT = 100 * 1024 * 1024;
    UpdateProblem(String message) { super(message); }

    static void checkSize(long bytes, int limit) throws UpdateProblem {
        if (bytes > limit) throw new UpdateProblem(String.format(Locale.US,
            "APK exceeds the %d MiB limit (%.2f MiB). Install the official APK manually.",
            limit / 1048576, bytes / 1048576.0));
    }

    static void checkResponse(int code) throws UpdateProblem {
        if (code == 200) return;
        String detail;
        if (code == 404) detail = "No APK at the update URL. Check the project repository.";
        else if (code == 403 || code == 401) detail = "Access denied. Check GitHub access on this network.";
        else if (code == 429) detail = "Too many requests. Wait before checking again.";
        else if (code >= 500) detail = "Server error. Check again later.";
        else if (code >= 300 && code < 400) detail = "Unexpected redirect. Check network sign-in.";
        else detail = "Expected an APK. Check the update URL.";
        throw new UpdateProblem("GitHub HTTP " + code + ". " + detail);
    }

    static String explain(Exception error, String stage) {
        if (error instanceof UpdateProblem) return error.getMessage();
        if (error instanceof UnknownHostException)
            return "Cannot resolve raw.githubusercontent.com. Check internet and DNS settings.";
        if (error instanceof SocketTimeoutException)
            return "GitHub timed out. Check your connection and retry.";
        if (error instanceof SSLException)
            return "Secure connection to GitHub failed. Check the device clock and network.";
        if (error instanceof ConnectException || error instanceof NoRouteToHostException)
            return "Cannot connect to GitHub. Check your network or firewall.";
        if (error instanceof SocketException)
            return "Connection dropped during the APK download. Check your network and retry.";
        if (error instanceof SecurityException)
            return "Android blocked " + stage + ". Check app permissions.";
        return "Error " + stage + " (" + error.getClass().getSimpleName() + "). Report this with your build number.";
    }
}
