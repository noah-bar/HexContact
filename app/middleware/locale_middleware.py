from fastapi import Request

from app.config.i18n import DEFAULT_LOCALE, SUPPORTED_LOCALES, set_locale


def _parse_accept_language(header: str) -> str:
    candidates: list[tuple[float, str]] = []
    for part in header.split(","):
        part = part.strip()
        if not part:
            continue
        if ";q=" in part:
            lang, q_str = part.rsplit(";q=", 1)
            try:
                q = float(q_str)
            except ValueError:
                q = 0.0
        else:
            lang, q = part, 1.0
        candidates.append((q, lang.strip().split("-")[0][:2].lower()))
    candidates.sort(key=lambda x: x[0], reverse=True)
    for _, lang in candidates:
        if lang in SUPPORTED_LOCALES:
            return lang
    return DEFAULT_LOCALE


async def locale_middleware(request: Request, call_next):
    header = request.headers.get("Accept-Language", "")
    set_locale(_parse_accept_language(header))
    return await call_next(request)