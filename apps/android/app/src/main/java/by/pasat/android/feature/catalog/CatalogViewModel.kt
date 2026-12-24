package by.pasat.android.feature.catalog

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.Retrofit

private const val SEARCH_DEBOUNCE_MS = 350L

data class CatalogUiState(
    val query: String = "",
    val selectedCategories: Set<CatalogCategory> = emptySet(),
    val priceCategory: CatalogPriceCategory? = null,
    val openNow: Boolean = false,
    val hasPhone: Boolean = false,
    val hasWebsite: Boolean = false,
    val hasAddress: Boolean = false,
    val excludeDuplicates: Boolean = false,
    val services: List<AutoServicePointDto> = emptyList(),
    val total: Int = 0,
    val nextCursor: String? = null,
    val isLoading: Boolean = false,
    val isLoadingMore: Boolean = false,
    val hasError: Boolean = false,
    val hasLoadMoreError: Boolean = false,
)

class CatalogViewModel(
    private val repository: CatalogRepository,
) : ViewModel() {
    private val _uiState = MutableStateFlow(CatalogUiState())
    val uiState: StateFlow<CatalogUiState> = _uiState.asStateFlow()

    private var searchJob: Job? = null
    private var loadJob: Job? = null

    init {
        reload()
    }

    fun onQueryChange(value: String) {
        val query = value.take(CatalogQuery.MAX_QUERY_LENGTH)
        if (query == _uiState.value.query) return

        _uiState.update {
            it.copy(query = query, nextCursor = null, hasLoadMoreError = false)
        }
        loadJob?.cancel()
        searchJob?.cancel()
        searchJob = viewModelScope.launch {
            delay(SEARCH_DEBOUNCE_MS)
            loadFirstPage()
        }
    }

    fun onCategoryToggle(category: CatalogCategory) {
        _uiState.update { state ->
            state.copy(
                selectedCategories = state.selectedCategories.toMutableSet().apply {
                    if (!add(category)) remove(category)
                },
            )
        }
        restartLoad()
    }

    fun onPriceCategoryChange(priceCategory: CatalogPriceCategory?) {
        _uiState.update { it.copy(priceCategory = priceCategory) }
        restartLoad()
    }

    fun onOpenNowChange(enabled: Boolean) {
        _uiState.update { it.copy(openNow = enabled) }
        restartLoad()
    }

    fun onHasPhoneChange(enabled: Boolean) {
        _uiState.update { it.copy(hasPhone = enabled) }
        restartLoad()
    }

    fun onHasWebsiteChange(enabled: Boolean) {
        _uiState.update { it.copy(hasWebsite = enabled) }
        restartLoad()
    }

    fun onHasAddressChange(enabled: Boolean) {
        _uiState.update { it.copy(hasAddress = enabled) }
        restartLoad()
    }

    fun onExcludeDuplicatesChange(enabled: Boolean) {
        _uiState.update { it.copy(excludeDuplicates = enabled) }
        restartLoad()
    }

    fun reload() {
        restartLoad()
    }

    fun loadNextPage() {
        val state = _uiState.value
        val cursor = state.nextCursor ?: return
        if (state.isLoading || state.isLoadingMore) return

        _uiState.update {
            it.copy(isLoadingMore = true, hasLoadMoreError = false)
        }
        loadJob = viewModelScope.launch {
            try {
                val response = repository.list(state.toCatalogQuery(cursor))
                _uiState.update { current ->
                    current.copy(
                        services = (current.services + response.items).distinctBy(AutoServicePointDto::id),
                        total = response.total,
                        nextCursor = response.nextCursor,
                        isLoadingMore = false,
                    )
                }
            } catch (error: CancellationException) {
                throw error
            } catch (error: Exception) {
                _uiState.update {
                    it.copy(isLoadingMore = false, hasLoadMoreError = true)
                }
            }
        }
    }

    private fun restartLoad() {
        searchJob?.cancel()
        loadJob?.cancel()
        loadJob = viewModelScope.launch { loadFirstPage() }
    }

    private suspend fun loadFirstPage() {
        val request = _uiState.value.toCatalogQuery(cursor = null)
        _uiState.update {
            it.copy(
                services = emptyList(),
                total = 0,
                nextCursor = null,
                isLoading = true,
                isLoadingMore = false,
                hasError = false,
                hasLoadMoreError = false,
            )
        }

        try {
            val response = repository.list(request)
            _uiState.update {
                it.copy(
                    services = response.items.distinctBy(AutoServicePointDto::id),
                    total = response.total,
                    nextCursor = response.nextCursor,
                    isLoading = false,
                )
            }
        } catch (error: CancellationException) {
            throw error
        } catch (error: Exception) {
            _uiState.update {
                it.copy(isLoading = false, hasError = true)
            }
        }
    }

    private fun CatalogUiState.toCatalogQuery(cursor: String?) = CatalogQuery(
        q = query,
        categories = selectedCategories,
        priceCategory = priceCategory,
        openNow = openNow,
        hasPhone = hasPhone,
        hasWebsite = hasWebsite,
        hasAddress = hasAddress,
        excludeDuplicates = excludeDuplicates,
        cursor = cursor,
        limit = CatalogQuery.DEFAULT_PAGE_SIZE,
    )

    companion object {
        fun factory(retrofit: Retrofit): ViewModelProvider.Factory =
            object : ViewModelProvider.Factory {
                override fun <T : ViewModel> create(modelClass: Class<T>): T {
                    require(modelClass.isAssignableFrom(CatalogViewModel::class.java))
                    @Suppress("UNCHECKED_CAST")
                    return CatalogViewModel(CatalogRepository(retrofit)) as T
                }
            }
    }
}
