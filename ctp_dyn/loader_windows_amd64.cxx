#define WIN32_LEAN_AND_MEAN
#define NOMINMAX
#include <windows.h>
#include <stdint.h>
#include <stdio.h>
#include <vector>

#include "../internal/ctpabi/symbols.h"
#include "ThostFtdcMdApi.h"
#include "ThostFtdcTraderApi.h"
#include "mdapi_wrap.h"
#include "traderapi_wrap.h"

// The Go caller supplies an absolute UTF-8 path. Resolve dependencies next
// to that DLL or in the default search directories, never via the CWD.
static HMODULE loadLibrary(const char* path, char* error)
{
    int size = MultiByteToWideChar(CP_UTF8, MB_ERR_INVALID_CHARS, path, -1, nullptr, 0);
    std::vector<wchar_t> wide(size);
    if (!size || !MultiByteToWideChar(CP_UTF8, MB_ERR_INVALID_CHARS, path, -1, wide.data(), size)) {
        snprintf(error, 256, "MultiByteToWideChar failed (%lu)", GetLastError());
        return nullptr;
    }
    HMODULE lib = LoadLibraryExW(wide.data(), nullptr, LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_DEFAULT_DIRS);
    if (!lib)
        snprintf(error, 256, "LoadLibraryExW failed (%lu)", GetLastError());
    return lib;
}

template <typename Factory>
static Factory loadFactory(void*& handle, const char*& version, const char* path,
                           const char* factoryName, const char* versionName, char* error)
{
    HMODULE lib = loadLibrary(path, error);
    if (!lib)
        return nullptr;
    handle = lib; // The SPI destructor owns this reference, including on failure.
    auto factory = reinterpret_cast<Factory>(GetProcAddress(lib, factoryName));
    if (!factory) {
        snprintf(error, 256, "GetProcAddress %s failed (%lu)", factoryName, GetLastError());
        return nullptr;
    }
    using Version = const char* (*)();
    auto getVersion = reinterpret_cast<Version>(GetProcAddress(lib, versionName));
    if (!getVersion) {
        snprintf(error, 256, "GetProcAddress %s failed (%lu)", versionName, GetLastError());
        return nullptr;
    }
    version = getVersion();
    if (!ctpVersionMatches(version)) {
        snprintf(error, 256, "expected CTP " CTP_EXPECTED_VERSION ", got %s", version ? version : "(null)");
        return nullptr;
    }
    return factory;
}

TTSCTPMdSpi::TTSCTPMdSpi(uintptr_t user, const char* path, const char* flowPath, bool udp,
                         bool multicast, bool production, char* error) : gUserApi(user)
{
    auto create = loadFactory<decltype(&CThostFtdcMdApi::CreateFtdcMdApi)>(
        dllHandle, apiVersion, path, CTP_MD_CREATE, CTP_MD_VERSION, error);
    if (create)
        pUserApi = create(flowPath, udp, multicast, production);
}

TTSCTPTraderSpi::TTSCTPTraderSpi(uintptr_t user, const char* path, const char* flowPath,
                                 bool production, char* error) : gUserApi(user)
{
    auto create = loadFactory<decltype(&CThostFtdcTraderApi::CreateFtdcTraderApi)>(
        dllHandle, apiVersion, path, CTP_TRADER_CREATE, CTP_TRADER_VERSION, error);
    if (create)
        pUserApi = create(flowPath, production);
}

template <typename Api>
static void closeLibrary(Api* api, void* handle)
{
    if (api) {
        api->RegisterSpi(nullptr);
        api->Release();
    }
    if (handle)
        FreeLibrary(static_cast<HMODULE>(handle));
}

TTSCTPMdSpi::~TTSCTPMdSpi() { closeLibrary(pUserApi, dllHandle); }
TTSCTPTraderSpi::~TTSCTPTraderSpi() { closeLibrary(pUserApi, dllHandle); }

const char* TTSCTPMdSpi::GetApiVersion() { return apiVersion; }
const char* TTSCTPTraderSpi::GetApiVersion() { return apiVersion; }
