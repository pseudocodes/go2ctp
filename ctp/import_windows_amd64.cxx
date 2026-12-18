// Clang targeting MSVC already emits the vendor's decorated names.
#ifdef __MINGW32__
#include "../internal/ctpabi/symbols.h"
#include "ThostFtdcMdApi.h"
#include "ThostFtdcTraderApi.h"

// GCC emits assembly text. Quote '?' and '@' for the GNU assembler.
#ifdef __clang__
#define CTP_IMPORT(name) __asm__(name)
#else
#define CTP_IMPORT(name) __asm__("\"" name "\"")
#endif

extern "C" decltype(CThostFtdcMdApi::CreateFtdcMdApi) createMd CTP_IMPORT(CTP_MD_CREATE);
extern "C" decltype(CThostFtdcMdApi::GetApiVersion) mdVersion CTP_IMPORT(CTP_MD_VERSION);
extern "C" decltype(CThostFtdcTraderApi::CreateFtdcTraderApi) createTrader CTP_IMPORT(CTP_TRADER_CREATE);
extern "C" decltype(CThostFtdcTraderApi::GetApiVersion) traderVersion CTP_IMPORT(CTP_TRADER_VERSION);

CThostFtdcMdApi* CThostFtdcMdApi::CreateFtdcMdApi(const char* path, bool udp, bool multicast, bool production)
{
    return createMd(path, udp, multicast, production);
}

CThostFtdcTraderApi* CThostFtdcTraderApi::CreateFtdcTraderApi(const char* path, bool production)
{
    return createTrader(path, production);
}

const char* CThostFtdcMdApi::GetApiVersion() { return mdVersion(); }
const char* CThostFtdcTraderApi::GetApiVersion() { return traderVersion(); }
#endif
