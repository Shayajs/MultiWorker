package mw;

import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Enumeration;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.zip.ZipEntry;
import java.util.zip.ZipFile;
import java.util.zip.ZipOutputStream;
import org.objectweb.asm.ClassReader;
import org.objectweb.asm.ClassVisitor;
import org.objectweb.asm.ClassWriter;
import org.objectweb.asm.Label;
import org.objectweb.asm.MethodVisitor;
import org.objectweb.asm.Opcodes;

public final class MasterTerrain {
    public static void main(String[] args) throws IOException {
        if (args.length != 2) {
            throw new IllegalArgumentException("usage: MasterTerrain in.jar out.jar");
        }
        Map<String, byte[]> entries = new LinkedHashMap<>();
        try (ZipFile zip = new ZipFile(args[0])) {
            Enumeration<? extends ZipEntry> list = zip.entries();
            while (list.hasMoreElements()) {
                ZipEntry entry = list.nextElement();
                if (entry.isDirectory()) {
                    continue;
                }
                byte[] data;
                try (InputStream in = zip.getInputStream(entry)) {
                    data = in.readAllBytes();
                }
                if (entry.getName().equals("puregero/multipaper/server/handlers/ReadChunkHandler.class")) {
                    data = transform(data);
                }
                entries.put(entry.getName(), data);
            }
        }
        try (ZipOutputStream out = new ZipOutputStream(Files.newOutputStream(Path.of(args[1])))) {
            for (Map.Entry<String, byte[]> entry : entries.entrySet()) {
                out.putNextEntry(new ZipEntry(entry.getKey()));
                out.write(entry.getValue());
                out.closeEntry();
            }
        }
    }

    static byte[] transform(byte[] bytes) {
        ClassReader reader = new ClassReader(bytes);
        ClassWriter writer = new ClassWriter(reader, 0);
        reader.accept(new ClassVisitor(Opcodes.ASM9, writer) {
            @Override
            public MethodVisitor visitMethod(int access, String name, String descriptor, String signature, String[] exceptions) {
                MethodVisitor method = super.visitMethod(access, name, descriptor, signature, exceptions);
                if ("checkIfLoadedOnAnotherServer".equals(name)) {
                    return new RegionDisk(method);
                }
                return method;
            }
        }, 0);
        return writer.toByteArray();
    }

    static final class RegionDisk extends MethodVisitor {
        private boolean neutralize;
        private boolean expectJump;
        private boolean skip;

        RegionDisk(MethodVisitor method) {
            super(Opcodes.ASM9, method);
        }

        @Override
        public void visitMethodInsn(int opcode, String owner, String name, String descriptor, boolean iface) {
            if (skip) {
                return;
            }
            super.visitMethodInsn(opcode, owner, name, descriptor, iface);
            if (opcode == Opcodes.INVOKESTATIC
                    && "puregero/multipaper/server/ChunkSubscriptionManager".equals(owner)
                    && "subscribe".equals(name)) {
                neutralize = true;
            }
        }

        @Override
        public void visitVarInsn(int opcode, int variable) {
            if (skip) {
                return;
            }
            super.visitVarInsn(opcode, variable);
            if (neutralize && opcode == Opcodes.ALOAD && variable == 6) {
                expectJump = true;
            }
        }

        @Override
        public void visitJumpInsn(int opcode, Label label) {
            if (skip) {
                return;
            }
            if (expectJump && opcode == Opcodes.IFNULL) {
                super.visitInsn(Opcodes.POP);
                super.visitJumpInsn(Opcodes.GOTO, label);
                expectJump = false;
                neutralize = false;
                skip = true;
                return;
            }
            super.visitJumpInsn(opcode, label);
        }

        @Override
        public void visitInsn(int opcode) {
            if (skip) {
                if (opcode == Opcodes.IRETURN) {
                    skip = false;
                }
                return;
            }
            super.visitInsn(opcode);
        }

        @Override
        public void visitTypeInsn(int opcode, String type) {
            if (skip) {
                return;
            }
            super.visitTypeInsn(opcode, type);
        }
    }
}
