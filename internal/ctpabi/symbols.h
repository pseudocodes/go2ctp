#pragma once

#include <string.h>

// MSVC x64 exports shared by the import-library and runtime bindings.
#define CTP_MD_CREATE      "?CreateFtdcMdApi@CThostFtdcMdApi@@SAPEAV1@PEBD_N1_N@Z"
#define CTP_MD_VERSION     "?GetApiVersion@CThostFtdcMdApi@@SAPEBDXZ"
#define CTP_TRADER_CREATE  "?CreateFtdcTraderApi@CThostFtdcTraderApi@@SAPEAV1@PEBD_N@Z"
#define CTP_TRADER_VERSION "?GetApiVersion@CThostFtdcTraderApi@@SAPEBDXZ"

#define CTP_EXPECTED_VERSION "6.7.16"

inline bool ctpVersionMatches(const char* version)
{
    if (!version)
        return false;
    if (*version == 'v' || *version == 'V')
        ++version;
    const char expected[] = CTP_EXPECTED_VERSION;
    const size_t n = sizeof(expected) - 1;
    return strncmp(version, expected, n) == 0 && (version[n] == '\0' || version[n] == '_');
}
