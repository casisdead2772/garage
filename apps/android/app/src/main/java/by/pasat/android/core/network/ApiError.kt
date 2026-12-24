package by.pasat.android.core.network

import java.io.IOException
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerializationException
import kotlinx.serialization.decodeFromString
import retrofit2.HttpException

@Serializable
data class ErrorResponse(
    @SerialName("error") val error: ApiErrorDto,
)

@Serializable
data class ApiErrorDto(
    @SerialName("code") val code: String,
    @SerialName("message") val message: String,
    @SerialName("request_id") val requestId: String,
)

class ApiException(
    val code: String? = null,
    val requestId: String? = null,
    val httpStatus: Int? = null,
    override val message: String,
    cause: Throwable? = null,
) : Exception(message, cause)

internal suspend fun <T> apiCall(block: suspend () -> T): T {
    try {
        return block()
    } catch (exception: HttpException) {
        throw exception.toApiException()
    } catch (exception: SerializationException) {
        throw ApiException(
            message = "Сервер вернул некорректный ответ.",
            cause = exception,
        )
    } catch (exception: IOException) {
        throw ApiException(
            message = "Не удалось связаться с сервером. Проверьте соединение.",
            cause = exception,
        )
    }
}

private fun HttpException.toApiException(): ApiException {
    val error = response()
        ?.errorBody()
        ?.let { body -> runCatching { body.string() }.getOrNull() }
        ?.let { body ->
            runCatching { ApiJson.decodeFromString<ErrorResponse>(body) }.getOrNull()
        }
        ?.error

    return ApiException(
        code = error?.code,
        requestId = error?.requestId,
        httpStatus = code(),
        message = error?.message ?: fallbackMessage(code()),
        cause = this,
    )
}

private fun fallbackMessage(status: Int): String = when (status) {
    401 -> "Сессия истекла. Войдите снова."
    403 -> "Недостаточно прав для этого действия."
    404 -> "Запрошенные данные не найдены."
    in 500..599 -> "Сервер временно недоступен. Попробуйте позже."
    else -> "Не удалось выполнить запрос. Попробуйте ещё раз."
}
