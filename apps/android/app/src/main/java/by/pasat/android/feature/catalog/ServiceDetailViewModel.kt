package by.pasat.android.feature.catalog

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.Retrofit

data class ServiceDetailUiState(
    val service: AutoServicePointDto? = null,
    val isLoading: Boolean = false,
    val hasError: Boolean = false,
)

class ServiceDetailViewModel(
    private val repository: CatalogRepository,
    private val serviceId: String,
) : ViewModel() {
    private val _uiState = MutableStateFlow(ServiceDetailUiState())
    val uiState: StateFlow<ServiceDetailUiState> = _uiState.asStateFlow()

    private var loadJob: Job? = null

    init {
        reload()
    }

    fun reload() {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            _uiState.update {
                it.copy(isLoading = true, hasError = false)
            }
            try {
                val service = repository.get(serviceId)
                _uiState.update {
                    it.copy(service = service, isLoading = false)
                }
            } catch (error: CancellationException) {
                throw error
            } catch (error: Exception) {
                _uiState.update {
                    it.copy(isLoading = false, hasError = true)
                }
            }
        }
    }

    companion object {
        fun factory(
            retrofit: Retrofit,
            serviceId: String,
        ): ViewModelProvider.Factory = object : ViewModelProvider.Factory {
            override fun <T : ViewModel> create(modelClass: Class<T>): T {
                require(modelClass.isAssignableFrom(ServiceDetailViewModel::class.java))
                @Suppress("UNCHECKED_CAST")
                return ServiceDetailViewModel(CatalogRepository(retrofit), serviceId) as T
            }
        }
    }
}
