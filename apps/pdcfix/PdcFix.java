package mw;

import java.io.IOException;
import java.lang.instrument.ClassFileTransformer;
import java.lang.instrument.Instrumentation;
import java.nio.file.Files;
import java.nio.file.Path;
import java.security.ProtectionDomain;
import org.objectweb.asm.ClassReader;
import org.objectweb.asm.ClassVisitor;
import org.objectweb.asm.ClassWriter;
import org.objectweb.asm.Handle;
import org.objectweb.asm.Label;
import org.objectweb.asm.MethodVisitor;
import org.objectweb.asm.Opcodes;

public final class PdcFix implements ClassFileTransformer {
    private static final String OWNER = "puregero/multipaper/MultiPaperDirtyCraftPersistentDataContainer";

    public static void premain(String args, Instrumentation instrumentation) {
        instrumentation.addTransformer(new PdcFix(), false);
    }

    public static void main(String[] args) throws IOException {
        byte[] in = Files.readAllBytes(Path.of(args[0]));
        byte[] out = transform(in);
        if (out == null) {
            throw new IllegalStateException("classe non reconnue");
        }
        Files.write(Path.of(args[1]), out);
    }

    @Override
    public byte[] transform(Module module, ClassLoader loader, String name, Class<?> type, ProtectionDomain domain, byte[] bytes) {
        try {
            if (OWNER.equals(name)) {
                return transform(bytes);
            }
            if ("puregero/multipaper/MultiPaper".equals(name)) {
                return transformTimeout(bytes);
            }
        } catch (RuntimeException error) {
            error.printStackTrace();
        }
        return null;
    }

    static byte[] transformTimeout(byte[] bytes) {
        ClassReader reader = new ClassReader(bytes);
        ClassWriter writer = new ClassWriter(reader, 0);
        reader.accept(new ClassVisitor(Opcodes.ASM9, writer) {
            @Override
            public MethodVisitor visitMethod(int access, String name, String descriptor, String signature, String[] exceptions) {
                MethodVisitor method = super.visitMethod(access, name, descriptor, signature, exceptions);
                if ("readRegionFile".equals(name) && "(Ljava/lang/String;Ljava/lang/String;II)Ljava/io/DataInput;".equals(descriptor)) {
                    return new MethodVisitor(Opcodes.ASM9, method) {
                        @Override
                        public void visitLdcInsn(Object value) {
                            if (value instanceof Long && ((Long) value).longValue() == 20L) {
                                super.visitLdcInsn(Long.valueOf(3L));
                                return;
                            }
                            super.visitLdcInsn(value);
                        }
                    };
                }
                return method;
            }
        }, 0);
        return writer.toByteArray();
    }

    static byte[] transform(byte[] bytes) {
        ClassReader reader = new ClassReader(bytes);
        if (!OWNER.equals(reader.getClassName())) {
            return null;
        }
        ClassWriter writer = new ClassWriter(reader, ClassWriter.COMPUTE_MAXS);
        reader.accept(new ClassVisitor(Opcodes.ASM9, writer) {
            @Override
            public MethodVisitor visitMethod(int access, String name, String descriptor, String signature, String[] exceptions) {
                MethodVisitor method = super.visitMethod(access, name, descriptor, signature, exceptions);
                if ("tick".equals(name) && "()V".equals(descriptor)) {
                    writeTick(method);
                    return new MethodVisitor(Opcodes.ASM9) {};
                }
                if ("<clinit>".equals(name) && "()V".equals(descriptor)) {
                    writeInit(method);
                    return new MethodVisitor(Opcodes.ASM9) {};
                }
                return method;
            }

            @Override
            public void visitEnd() {
                writeHash(super.visitMethod(Opcodes.ACC_PUBLIC, "hashCode", "()I", null, null));
                writeSame(super.visitMethod(Opcodes.ACC_PUBLIC, "equals", "(Ljava/lang/Object;)Z", null, null));
                super.visitEnd();
            }
        }, ClassReader.EXPAND_FRAMES);
        return writer.toByteArray();
    }

    private static void writeInit(MethodVisitor method) {
        method.visitCode();
        method.visitMethodInsn(Opcodes.INVOKESTATIC, "java/util/concurrent/ConcurrentHashMap", "newKeySet", "()Ljava/util/concurrent/ConcurrentHashMap$KeySetView;", false);
        method.visitFieldInsn(Opcodes.PUTSTATIC, OWNER, "dirtyContainers", "Ljava/util/Set;");
        method.visitInsn(Opcodes.RETURN);
        method.visitMaxs(1, 0);
        method.visitEnd();
    }

    private static void writeTick(MethodVisitor method) {
        method.visitCode();
        Label tryStart = new Label();
        Label tryEnd = new Label();
        Label handler = new Label();
        method.visitTryCatchBlock(tryStart, tryEnd, handler, "java/util/ConcurrentModificationException");
        method.visitLabel(tryStart);
        method.visitTypeInsn(Opcodes.NEW, "java/util/ArrayList");
        method.visitInsn(Opcodes.DUP);
        method.visitFieldInsn(Opcodes.GETSTATIC, OWNER, "dirtyContainers", "Ljava/util/Set;");
        method.visitMethodInsn(Opcodes.INVOKESPECIAL, "java/util/ArrayList", "<init>", "(Ljava/util/Collection;)V", false);
        method.visitVarInsn(Opcodes.ASTORE, 0);
        method.visitFieldInsn(Opcodes.GETSTATIC, OWNER, "dirtyContainers", "Ljava/util/Set;");
        method.visitMethodInsn(Opcodes.INVOKEINTERFACE, "java/util/Set", "clear", "()V", true);
        method.visitInsn(Opcodes.ACONST_NULL);
        method.visitVarInsn(Opcodes.ASTORE, 2);
        method.visitInsn(Opcodes.ACONST_NULL);
        method.visitVarInsn(Opcodes.ASTORE, 3);
        method.visitInsn(Opcodes.ACONST_NULL);
        method.visitVarInsn(Opcodes.ASTORE, 4);
        method.visitVarInsn(Opcodes.ALOAD, 0);
        method.visitMethodInsn(Opcodes.INVOKEVIRTUAL, "java/util/ArrayList", "iterator", "()Ljava/util/Iterator;", false);
        method.visitVarInsn(Opcodes.ASTORE, 1);

        Label loop = new Label();
        Label after = new Label();
        Label keep = new Label();
        Label end = new Label();
        method.visitLabel(loop);
        method.visitFrame(Opcodes.F_FULL, 5, new Object[] {
            "java/util/ArrayList",
            "java/util/Iterator",
            OWNER,
            "net/minecraft/world/entity/Entity",
            "io/papermc/paper/chunk/system/scheduling/NewChunkHolder"
        }, 0, null);
        method.visitVarInsn(Opcodes.ALOAD, 1);
        method.visitMethodInsn(Opcodes.INVOKEINTERFACE, "java/util/Iterator", "hasNext", "()Z", true);
        method.visitJumpInsn(Opcodes.IFEQ, end);
        method.visitVarInsn(Opcodes.ALOAD, 1);
        method.visitMethodInsn(Opcodes.INVOKEINTERFACE, "java/util/Iterator", "next", "()Ljava/lang/Object;", true);
        method.visitTypeInsn(Opcodes.CHECKCAST, OWNER);
        method.visitVarInsn(Opcodes.ASTORE, 2);
        method.visitVarInsn(Opcodes.ALOAD, 2);
        method.visitFieldInsn(Opcodes.GETFIELD, OWNER, "entity", "Lorg/bukkit/craftbukkit/v1_20_R1/entity/CraftEntity;");
        method.visitMethodInsn(Opcodes.INVOKEVIRTUAL, "org/bukkit/craftbukkit/v1_20_R1/entity/CraftEntity", "getHandle", "()Lnet/minecraft/world/entity/Entity;", false);
        method.visitVarInsn(Opcodes.ASTORE, 3);
        method.visitVarInsn(Opcodes.ALOAD, 3);
        method.visitMethodInsn(Opcodes.INVOKEVIRTUAL, "net/minecraft/world/entity/Entity", "dI", "()Lnet/minecraft/world/level/World;", false);
        method.visitTypeInsn(Opcodes.CHECKCAST, "net/minecraft/server/level/WorldServer");
        method.visitVarInsn(Opcodes.ALOAD, 3);
        method.visitMethodInsn(Opcodes.INVOKEVIRTUAL, "net/minecraft/world/entity/Entity", "dk", "()Lnet/minecraft/world/level/ChunkCoordIntPair;", false);
        method.visitFieldInsn(Opcodes.GETFIELD, "net/minecraft/world/level/ChunkCoordIntPair", "e", "I");
        method.visitVarInsn(Opcodes.ALOAD, 3);
        method.visitMethodInsn(Opcodes.INVOKEVIRTUAL, "net/minecraft/world/entity/Entity", "dk", "()Lnet/minecraft/world/level/ChunkCoordIntPair;", false);
        method.visitFieldInsn(Opcodes.GETFIELD, "net/minecraft/world/level/ChunkCoordIntPair", "f", "I");
        method.visitMethodInsn(Opcodes.INVOKESTATIC, "puregero/multipaper/MultiPaper", "getChunkHolder", "(Lnet/minecraft/server/level/WorldServer;II)Lio/papermc/paper/chunk/system/scheduling/NewChunkHolder;", false);
        method.visitVarInsn(Opcodes.ASTORE, 4);
        method.visitVarInsn(Opcodes.ALOAD, 4);
        method.visitJumpInsn(Opcodes.IFNULL, after);
        method.visitVarInsn(Opcodes.ALOAD, 4);
        method.visitFieldInsn(Opcodes.GETFIELD, "io/papermc/paper/chunk/system/scheduling/NewChunkHolder", "externalEntitiesSubscribers", "Ljava/util/Set;");
        method.visitVarInsn(Opcodes.ALOAD, 3);
        method.visitVarInsn(Opcodes.ALOAD, 2);
        method.visitInvokeDynamicInsn("get", "(Lnet/minecraft/world/entity/Entity;L" + OWNER + ";)Ljava/util/function/Supplier;",
            new Handle(Opcodes.H_INVOKESTATIC, "java/lang/invoke/LambdaMetafactory", "metafactory", "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/invoke/MethodType;Ljava/lang/invoke/MethodHandle;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;", false),
            org.objectweb.asm.Type.getType("()Ljava/lang/Object;"),
            new Handle(Opcodes.H_INVOKESTATIC, OWNER, "lambda$tick$0", "(Lnet/minecraft/world/entity/Entity;L" + OWNER + ";)Lpuregero/multipaper/externalserverprotocol/ExternalServerPacket;", false),
            org.objectweb.asm.Type.getType("()Lpuregero/multipaper/externalserverprotocol/ExternalServerPacket;"));
        method.visitMethodInsn(Opcodes.INVOKESTATIC, "puregero/multipaper/MultiPaper", "broadcastPacketToExternalServers", "(Ljava/util/Collection;Ljava/util/function/Supplier;)V", false);
        method.visitLabel(after);
        method.visitFrame(Opcodes.F_SAME, 0, null, 0, null);
        method.visitFieldInsn(Opcodes.GETSTATIC, OWNER, "dirtyContainers", "Ljava/util/Set;");
        method.visitVarInsn(Opcodes.ALOAD, 2);
        method.visitMethodInsn(Opcodes.INVOKEINTERFACE, "java/util/Set", "contains", "(Ljava/lang/Object;)Z", true);
        method.visitJumpInsn(Opcodes.IFNE, keep);
        method.visitVarInsn(Opcodes.ALOAD, 2);
        method.visitFieldInsn(Opcodes.GETFIELD, OWNER, "modifiedKeys", "Ljava/util/Set;");
        method.visitMethodInsn(Opcodes.INVOKEINTERFACE, "java/util/Set", "clear", "()V", true);
        method.visitLabel(keep);
        method.visitFrame(Opcodes.F_SAME, 0, null, 0, null);
        method.visitJumpInsn(Opcodes.GOTO, loop);
        method.visitLabel(end);
        method.visitFrame(Opcodes.F_SAME, 0, null, 0, null);
        method.visitInsn(Opcodes.RETURN);
        method.visitLabel(tryEnd);
        method.visitLabel(handler);
        method.visitFrame(Opcodes.F_FULL, 0, new Object[] {}, 1, new Object[] {"java/util/ConcurrentModificationException"});
        method.visitInsn(Opcodes.POP);
        method.visitInsn(Opcodes.RETURN);
        method.visitMaxs(0, 0);
        method.visitEnd();
    }

    private static void writeHash(MethodVisitor method) {
        method.visitCode();
        method.visitVarInsn(Opcodes.ALOAD, 0);
        method.visitMethodInsn(Opcodes.INVOKESTATIC, "java/lang/System", "identityHashCode", "(Ljava/lang/Object;)I", false);
        method.visitInsn(Opcodes.IRETURN);
        method.visitMaxs(1, 1);
        method.visitEnd();
    }

    private static void writeSame(MethodVisitor method) {
        method.visitCode();
        Label other = new Label();
        method.visitVarInsn(Opcodes.ALOAD, 0);
        method.visitVarInsn(Opcodes.ALOAD, 1);
        method.visitJumpInsn(Opcodes.IF_ACMPNE, other);
        method.visitInsn(Opcodes.ICONST_1);
        method.visitInsn(Opcodes.IRETURN);
        method.visitLabel(other);
        method.visitFrame(Opcodes.F_SAME, 0, null, 0, null);
        method.visitInsn(Opcodes.ICONST_0);
        method.visitInsn(Opcodes.IRETURN);
        method.visitMaxs(2, 2);
        method.visitEnd();
    }
}
