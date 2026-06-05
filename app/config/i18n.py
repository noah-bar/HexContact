from contextvars import ContextVar

TRANSLATIONS: dict[str, dict[str, str]] = {
    "en": {
        "contact.success": "Your message has been sent successfully.",
        "contact.error": "Failed to send email.",
        "rate_limit.exceeded": "Too many requests. Please try again later.",
        "validation.missing": "This field is required.",
        "validation.string_type": "This field must be a string.",
        "validation.email": "Invalid email address.",
        "validation.unknown": "Invalid value.",
    },
    "fr": {
        "contact.success": "Votre message a bien été envoyé.",
        "contact.error": "Erreur lors de l'envoi de l'email.",
        "rate_limit.exceeded": "Trop de requêtes. Veuillez réessayer plus tard.",
        "validation.missing": "Ce champ est obligatoire.",
        "validation.string_type": "Ce champ doit être une chaîne de caractères.",
        "validation.email": "Adresse email invalide.",
        "validation.unknown": "Valeur invalide.",
    },
}

DEFAULT_LOCALE = "en"
SUPPORTED_LOCALES = set(TRANSLATIONS)

VALIDATION_ERROR_MAP: dict[str, str] = {
    "missing": "validation.missing",
    "string_type": "validation.string_type",
    "value_error": "validation.email",
}

_locale_var: ContextVar[str] = ContextVar("locale", default=DEFAULT_LOCALE)


def set_locale(locale: str) -> None:
    _locale_var.set(locale if locale in SUPPORTED_LOCALES else DEFAULT_LOCALE)


def get_locale() -> str:
    return _locale_var.get()


def t(key: str) -> str:
    locale = _locale_var.get()
    return TRANSLATIONS.get(locale, TRANSLATIONS[DEFAULT_LOCALE]).get(key, key)


def t_validation(error_type: str) -> str:
    key = VALIDATION_ERROR_MAP.get(error_type, "validation.unknown")
    return t(key)