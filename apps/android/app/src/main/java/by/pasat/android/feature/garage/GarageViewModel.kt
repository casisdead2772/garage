package by.pasat.android.feature.garage

import pl.garage.android.BuildConfig

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.Retrofit

enum class GarageError {
    LOAD,
    SAVE,
}

data class GarageUiState(
    val vehicles: List<GarageVehicle> = emptyList(),
    val totalCostMinor: Long = 0,
    val currency: String = BuildConfig.CURRENCY,
    val isLoading: Boolean = false,
    val isSaving: Boolean = false,
    val error: GarageError? = null,
)

data class VehicleDetailUiState(
    val detail: GarageVehicleDetail? = null,
    val isLoading: Boolean = false,
    val isSaving: Boolean = false,
    val error: GarageError? = null,
)

class GarageViewModel(private val repository: GarageRepository) : ViewModel() {
    private val _uiState = MutableStateFlow(GarageUiState())
    val uiState: StateFlow<GarageUiState> = _uiState.asStateFlow()

    init {
        refresh()
    }

    fun refresh() {
        if (_uiState.value.isLoading || _uiState.value.isSaving) return
        viewModelScope.launch { loadVehicles() }
    }

    fun createVehicle(input: GarageVehicleInput, onSaved: () -> Unit) {
        if (_uiState.value.isSaving) return
        viewModelScope.launch {
            _uiState.update { it.copy(isSaving = true, error = null) }
            try {
                repository.createVehicle(input)
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (_: Exception) {
                _uiState.update { it.copy(isSaving = false, error = GarageError.SAVE) }
                return@launch
            }
            onSaved()
            loadVehicles()
        }
    }

    private suspend fun loadVehicles() {
        _uiState.update { it.copy(isLoading = true, error = null) }
        try {
            val result = repository.listVehicles()
            _uiState.update {
                it.copy(
                    vehicles = result.items,
                    totalCostMinor = result.totalCostMinor,
                    currency = result.currency,
                    isLoading = false,
                    isSaving = false,
                    error = null,
                )
            }
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (_: Exception) {
            _uiState.update {
                it.copy(isLoading = false, isSaving = false, error = GarageError.LOAD)
            }
        }
    }
}

class VehicleDetailViewModel(
    private val repository: GarageRepository,
    private val vehicleId: String,
) : ViewModel() {
    private val _uiState = MutableStateFlow(VehicleDetailUiState())
    val uiState: StateFlow<VehicleDetailUiState> = _uiState.asStateFlow()

    init {
        refresh()
    }

    fun refresh() {
        if (_uiState.value.isLoading || _uiState.value.isSaving) return
        viewModelScope.launch { loadVehicle() }
    }

    fun updateVehicle(input: GarageVehicleInput, onSaved: () -> Unit) {
        mutate(onSaved) { repository.updateVehicle(vehicleId, input) }
    }

    fun createMaintenanceEntry(input: GarageMaintenanceEntryInput, onSaved: () -> Unit) {
        mutate(onSaved) { repository.createMaintenanceEntry(vehicleId, input) }
    }

    fun updateMaintenanceEntry(
        entryId: String,
        input: GarageMaintenanceEntryInput,
        onSaved: () -> Unit,
    ) {
        mutate(onSaved) { repository.updateMaintenanceEntry(entryId, input) }
    }

    fun createFuelEntry(input: GarageFuelEntryInput, onSaved: () -> Unit) {
        mutate(onSaved) { repository.createFuelEntry(vehicleId, input) }
    }

    fun updateFuelEntry(entryId: String, input: GarageFuelEntryInput, onSaved: () -> Unit) {
        mutate(onSaved) { repository.updateFuelEntry(entryId, input) }
    }

    fun updateReminder(
        reminderId: String,
        input: GarageMaintenanceReminderInput,
        onSaved: () -> Unit,
    ) {
        mutate(onSaved) { repository.updateReminder(reminderId, input) }
    }

    private fun mutate(onSaved: () -> Unit, request: suspend () -> Any) {
        if (_uiState.value.isSaving) return
        viewModelScope.launch {
            _uiState.update { it.copy(isSaving = true, error = null) }
            try {
                request()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (_: Exception) {
                _uiState.update { it.copy(isSaving = false, error = GarageError.SAVE) }
                return@launch
            }
            onSaved()
            loadVehicle()
        }
    }

    private suspend fun loadVehicle() {
        _uiState.update { it.copy(isLoading = true, error = null) }
        try {
            val result = repository.getVehicle(vehicleId)
            _uiState.update {
                it.copy(
                    detail = result,
                    isLoading = false,
                    isSaving = false,
                    error = null,
                )
            }
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (_: Exception) {
            _uiState.update {
                it.copy(isLoading = false, isSaving = false, error = GarageError.LOAD)
            }
        }
    }
}

class GarageViewModelFactory(private val retrofit: Retrofit) : ViewModelProvider.Factory {
    override fun <T : ViewModel> create(modelClass: Class<T>): T {
        if (modelClass.isAssignableFrom(GarageViewModel::class.java)) {
            @Suppress("UNCHECKED_CAST")
            return GarageViewModel(GarageRepository(retrofit)) as T
        }
        throw IllegalArgumentException("Unsupported ViewModel class: ${modelClass.name}")
    }
}

class VehicleDetailViewModelFactory(
    private val retrofit: Retrofit,
    private val vehicleId: String,
) : ViewModelProvider.Factory {
    override fun <T : ViewModel> create(modelClass: Class<T>): T {
        if (modelClass.isAssignableFrom(VehicleDetailViewModel::class.java)) {
            @Suppress("UNCHECKED_CAST")
            return VehicleDetailViewModel(GarageRepository(retrofit), vehicleId) as T
        }
        throw IllegalArgumentException("Unsupported ViewModel class: ${modelClass.name}")
    }
}
