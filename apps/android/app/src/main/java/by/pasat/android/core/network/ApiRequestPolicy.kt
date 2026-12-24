package by.pasat.android.core.network

import okhttp3.Request
import retrofit2.Invocation

internal object ApiRequestPolicy {
    private val publicAuthPaths = setOf(
        "/api/v1/auth/otp/request",
        "/api/v1/auth/otp/verify",
        "/api/v1/auth/refresh",
        "/api/v1/auth/logout",
    )
    private val claimPath = Regex("^/api/v1/auto-service-points/[^/]+/claims/?$")

    fun requiresAuthentication(request: Request): Boolean {
        val path = request.url.encodedPath
        if (path in publicAuthPaths) {
            return false
        }

        val protectedMethod = request.tag(Invocation::class.java)
            ?.method()
            ?.getAnnotation(ProtectedApi::class.java) != null
        return protectedMethod ||
            path == "/api/v1/auth/me" ||
            path.startsWith("/api/v1/admin/") ||
            path.startsWith("/api/v1/garage/") ||
            claimPath.matches(path)
    }
}
