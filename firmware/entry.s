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
.section .connect,"ax",%progbits
.thumb_func
connect_call:
 bl connected
.section .gain,"ax",%progbits
.thumb_func
gain_call:
 b.w gain_entry
.text
.thumb_func
gain_entry:
 strb.w r3,[r4,#0xee]
 push {r0-r3,r12,lr}
 mov r0,r4
 mov r1,r3
 bl host_gain
 pop {r0-r3,r12,lr}
 ldr.w pc,gain_resume
.balign 4
gain_resume: .word 0x0c0da8a9
