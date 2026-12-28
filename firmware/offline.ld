ENTRY(ui_event)
SECTIONS {
 .rolecall 0x0c076c34 : { *(.rolecall) }
 .feed 0x0c0f6dc0 : { *(.feed) }
 .voicecall 0x0c0f6f5c : { *(.voicecall) }
 .event 0x0c120dbe : { *(.event) }
 .text 0x0c1d1000 : { *(.text*) *(.rodata*) }
 .bank 0x0c1d2000 : { *(.bank) }
 .bss 0x200a2228 (NOLOAD) : { *(.bss*) }
 /DISCARD/ : { *(.ARM.exidx*) *(.ARM.extab*) }
}
ASSERT(SIZEOF(.event)==4,"expected one BL")
ASSERT(SIZEOF(.bss)<=48,"state allocation exceeded")
ASSERT(SIZEOF(.text)<4096,"code footprint exceeded")
ASSERT(SIZEOF(.voicecall)==4,"expected one lookup BL")
ASSERT(SIZEOF(.bank)<=0x5e000,"bank footprint exceeded")
ASSERT(SIZEOF(.rolecall)==4,"expected one role BL")
ASSERT(SIZEOF(.feed)==4,"expected one feed BL")
