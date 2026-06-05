import logging

from fastapi import APIRouter, HTTPException, Request, status

from app.config.i18n import t
from app.config.limiter import limiter
from app.schemas.contact import ContactForm
from app.services.email_service import send_contact_email

logger = logging.getLogger(__name__)

router = APIRouter()


@router.post("/contact", status_code=status.HTTP_200_OK)
@limiter.limit("5/hour")
async def contact(
    request: Request,
    form: ContactForm,
):
    if form.website:
        return {"message": t("contact.success")}

    try:
        await send_contact_email(
            last_name=form.last_name,
            first_name=form.first_name,
            email=form.email,
            company=form.company,
            message=form.message,
        )
        return {"message": t("contact.success")}
    except Exception:
        logger.exception("Failed to send contact email from %s", form.email)
        raise HTTPException(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            detail=t("contact.error"),
        )