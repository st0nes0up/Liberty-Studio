.syntax unified
.thumb
.section .event,"ax",%progbits
.global event_call
.thumb_func
event_call:
 bl ui_event
.section .voicecall,"ax",%progbits
.thumb_func
voice_lookup_call:
 bl lookup_voice
.section .bank,"a",%progbits
.global clips
clips:
.incbin "voice.dat"
.global clips_end
clips_end:
.section .rolecall,"ax",%progbits
.thumb_func
role_call:
 bl role_complete

.section .bank,"a",%progbits
.balign 4
.global bright,bright_end
bright:
.incbin "bright.dat"
bright_end:
.section .feed,"ax",%progbits
.thumb_func
feed_call:
 bl fill_prompt
