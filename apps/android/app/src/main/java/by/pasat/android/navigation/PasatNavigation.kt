package by.pasat.android.navigation

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.List
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavHostController
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import by.pasat.android.AppContainer
import by.pasat.android.R
import by.pasat.android.feature.auth.AccountScreen
import by.pasat.android.feature.auth.AuthStage
import by.pasat.android.feature.auth.AuthViewModel
import by.pasat.android.feature.auth.LoginScreen
import by.pasat.android.feature.catalog.CatalogScreen
import by.pasat.android.feature.catalog.CatalogViewModel
import by.pasat.android.feature.catalog.ServiceDetailScreen
import by.pasat.android.feature.catalog.ServiceDetailViewModel
import by.pasat.android.feature.garage.GarageScreen
import by.pasat.android.feature.garage.GarageViewModel
import by.pasat.android.feature.garage.GarageViewModelFactory
import by.pasat.android.feature.garage.VehicleDetailScreen
import by.pasat.android.feature.garage.VehicleDetailViewModel
import by.pasat.android.feature.garage.VehicleDetailViewModelFactory

private const val SERVICE_ID = "serviceId"
private const val VEHICLE_ID = "vehicleId"

internal object PasatRoutes {
    const val Catalog = "catalog"
    const val Garage = "garage"
    const val Account = "account"
    const val Service = "service/{$SERVICE_ID}"
    const val Vehicle = "vehicle/{$VEHICLE_ID}"

    fun service(serviceId: String) = "service/$serviceId"
    fun vehicle(vehicleId: String) = "vehicle/$vehicleId"
}

private data class BottomDestination(
    val route: String,
    @StringRes val labelRes: Int,
    val icon: ImageVector,
)

private val bottomDestinations = listOf(
    BottomDestination(PasatRoutes.Catalog, R.string.catalog, Icons.AutoMirrored.Filled.List),
    BottomDestination(PasatRoutes.Garage, R.string.garage, Icons.Default.Home),
    BottomDestination(PasatRoutes.Account, R.string.profile, Icons.Default.Person),
)

@Composable
fun PasatApp(container: AppContainer) {
    val navController = rememberNavController()
    val authViewModel: AuthViewModel = viewModel(
        factory = AuthViewModel.factory(container.authRepository),
    )
    val authState by authViewModel.uiState.collectAsStateWithLifecycle()
    val hasSession by container.sessionManager.isAuthenticated.collectAsStateWithLifecycle()
    val backStackEntry by navController.currentBackStackEntryAsState()
    val currentDestination = backStackEntry?.destination
    val showBottomBar = bottomDestinations.any { it.route == currentDestination?.route }

    LaunchedEffect(authViewModel) {
        authViewModel.restoreSession()
    }

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        bottomBar = {
            if (showBottomBar) {
                NavigationBar(containerColor = MaterialTheme.colorScheme.surface) {
                    bottomDestinations.forEach { destination ->
                        NavigationBarItem(
                            selected = currentDestination?.hierarchy?.any {
                                it.route == destination.route
                            } == true,
                            onClick = {
                                navController.navigate(destination.route) {
                                    popUpTo(navController.graph.findStartDestination().id) {
                                        saveState = true
                                    }
                                    launchSingleTop = true
                                    restoreState = true
                                }
                            },
                            icon = {
                                Icon(
                                    imageVector = destination.icon,
                                    contentDescription = null,
                                )
                            },
                            label = { Text(stringResource(destination.labelRes)) },
                        )
                    }
                }
            }
        },
    ) { innerPadding ->
        PasatNavHost(
            navController = navController,
            container = container,
            authViewModel = authViewModel,
            isAuthenticated = hasSession && authState.stage == AuthStage.ACCOUNT && authState.user != null,
            userId = authState.user?.id,
            modifier = Modifier.padding(innerPadding),
        )
    }
}

@Composable
private fun PasatNavHost(
    navController: NavHostController,
    container: AppContainer,
    authViewModel: AuthViewModel,
    isAuthenticated: Boolean,
    userId: String?,
    modifier: Modifier = Modifier,
) {
    NavHost(
        navController = navController,
        startDestination = PasatRoutes.Catalog,
        modifier = modifier,
    ) {
        composable(PasatRoutes.Catalog) {
            val catalogViewModel: CatalogViewModel = viewModel(
                factory = CatalogViewModel.factory(container.network.retrofit),
            )
            CatalogScreen(
                viewModel = catalogViewModel,
                onServiceClick = { navController.navigate(PasatRoutes.service(it)) },
            )
        }
        composable(
            route = PasatRoutes.Service,
            arguments = listOf(navArgument(SERVICE_ID) { type = NavType.StringType }),
        ) { entry ->
            val serviceId = requireNotNull(entry.arguments).getString(SERVICE_ID).orEmpty()
            val detailViewModel: ServiceDetailViewModel = viewModel(
                factory = ServiceDetailViewModel.factory(container.network.retrofit, serviceId),
            )
            ServiceDetailScreen(
                viewModel = detailViewModel,
                onBack = navController::popBackStack,
            )
        }
        composable(PasatRoutes.Garage) {
            if (isAuthenticated) {
                val garageViewModel: GarageViewModel = viewModel(
                    key = "garage:${userId.orEmpty()}",
                    factory = GarageViewModelFactory(container.network.retrofit),
                )
                GarageScreen(
                    viewModel = garageViewModel,
                    onVehicleSelected = { navController.navigate(PasatRoutes.vehicle(it)) },
                )
            } else {
                LoginScreen(viewModel = authViewModel)
            }
        }
        composable(PasatRoutes.Account) {
            if (isAuthenticated) {
                AccountScreen(viewModel = authViewModel)
            } else {
                LoginScreen(viewModel = authViewModel)
            }
        }
        composable(
            route = PasatRoutes.Vehicle,
            arguments = listOf(navArgument(VEHICLE_ID) { type = NavType.StringType }),
        ) { entry ->
            val vehicleId = requireNotNull(entry.arguments).getString(VEHICLE_ID).orEmpty()
            if (isAuthenticated) {
                val detailViewModel: VehicleDetailViewModel = viewModel(
                    key = "vehicle:${userId.orEmpty()}:$vehicleId",
                    factory = VehicleDetailViewModelFactory(
                        container.network.retrofit,
                        vehicleId,
                    ),
                )
                VehicleDetailScreen(
                    viewModel = detailViewModel,
                    onBack = navController::popBackStack,
                )
            } else {
                LoginScreen(viewModel = authViewModel)
            }
        }
    }
}
