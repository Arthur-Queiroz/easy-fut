alter table match_award_images
    drop constraint if exists match_award_images_whatsapp_status_check;

alter table match_award_images
    add constraint match_award_images_whatsapp_status_check
    check (whatsapp_status in ('pending', 'sending', 'sent', 'failed', 'skipped'));
