#!/bin/sh
set -eu
python voicebank.py
clang --target=arm-none-eabi -mcpu=cortex-m4 -mthumb -Os -ffreestanding -Wall -Wextra -Werror -fno-builtin -nostdlib -fuse-ld=lld -Wl,-T,offline.ld entry.s controls.c -o controls.elf
llvm-objcopy -O binary --only-section=.text controls.elf controls.bin
llvm-objcopy -O binary --only-section=.event controls.elf event.bin
llvm-objcopy -O binary --only-section=.voicecall controls.elf voicecall.bin
llvm-objcopy -O binary --only-section=.rolecall controls.elf rolecall.bin
llvm-nm controls.elf > symbols.txt
llvm-objcopy -O binary --only-section=.feed controls.elf feed.bin
llvm-objcopy -O binary --only-section=.connect controls.elf connect.bin
llvm-objcopy -O binary --only-section=.gain controls.elf gain.bin
