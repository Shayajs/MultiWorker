package mw.trace;

import io.netty.channel.Channel;
import io.netty.channel.ChannelDuplexHandler;
import io.netty.channel.ChannelHandlerContext;
import io.netty.channel.ChannelPromise;
import java.io.File;
import java.io.FileOutputStream;
import java.io.OutputStreamWriter;
import java.io.PrintWriter;
import java.lang.reflect.Field;
import java.lang.reflect.Modifier;
import java.nio.charset.StandardCharsets;
import java.time.LocalDateTime;
import java.time.format.DateTimeFormatter;
import java.util.HashMap;
import java.util.IdentityHashMap;
import java.util.Map;
import org.bukkit.Bukkit;
import org.bukkit.Location;
import org.bukkit.Material;
import org.bukkit.Tag;
import org.bukkit.block.Block;
import org.bukkit.block.BlockFace;
import org.bukkit.block.data.Bisected;
import org.bukkit.block.data.type.Door;
import org.bukkit.entity.Player;
import org.bukkit.event.EventHandler;
import org.bukkit.event.EventPriority;
import org.bukkit.event.Listener;
import org.bukkit.event.block.Action;
import org.bukkit.event.block.BlockBreakEvent;
import org.bukkit.event.block.BlockPhysicsEvent;
import org.bukkit.event.block.BlockPlaceEvent;
import org.bukkit.event.player.PlayerAnimationEvent;
import org.bukkit.event.player.PlayerInteractEvent;
import org.bukkit.event.player.PlayerJoinEvent;
import org.bukkit.event.player.PlayerQuitEvent;
import org.bukkit.plugin.java.JavaPlugin;

public final class Trace extends JavaPlugin implements Listener {
    private static final DateTimeFormatter CLOCK = DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss");
    private final Map<String, String> seen = new HashMap<>();
    private final Map<String, Long> seenAt = new HashMap<>();
    private PrintWriter out;

    @Override
    public void onEnable() {
        File folder = getDataFolder();
        if (!folder.isDirectory() && !folder.mkdirs()) {
            getLogger().warning("dossier de journal impossible");
            return;
        }
        openLog(new File(folder, "trace.log"));
        Bukkit.getPluginManager().registerEvents(this, this);
        line("demarrage " + System.getProperty("bungeecordName", "?"));
        for (Player player : Bukkit.getOnlinePlayers()) {
            listen(player);
        }
        getLogger().info("journal local plugins/Trace/trace.log");
    }

    @Override
    public void onDisable() {
        line("arret");
        if (out != null) {
            out.close();
        }
    }

    @EventHandler
    public void onJoin(PlayerJoinEvent event) {
        Bukkit.getScheduler().runTask(this, () -> listen(event.getPlayer()));
    }

    @EventHandler
    public void onQuit(PlayerQuitEvent event) {
        forget(event.getPlayer());
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = false)
    public void onUse(PlayerInteractEvent event) {
        Block block = event.getClickedBlock();
        Action action = event.getAction();
        String hand = event.getHand() == null ? "-" : event.getHand().name().toLowerCase();
        String spot = block == null ? "air" : place(block) + " " + block.getType().name().toLowerCase();
        line("clic " + who(event.getPlayer()) + " " + action.name().toLowerCase() + " " + hand
                + " annule=" + event.isCancelled() + " " + spot);
        if (block == null || !watched(block.getType())) {
            return;
        }
        if (action != Action.RIGHT_CLICK_BLOCK && action != Action.PHYSICAL && action != Action.LEFT_CLICK_BLOCK) {
            return;
        }
        halves(block, "etat");
        String before = block.getBlockData().getAsString();
        Bukkit.getScheduler().runTaskLater(this, () -> later(block, before, "tick+1"), 1L);
        Bukkit.getScheduler().runTaskLater(this, () -> later(block, before, "tick+10"), 10L);
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = false)
    public void onSwing(PlayerAnimationEvent event) {
        Player player = event.getPlayer();
        Block target = player.getTargetBlockExact(6);
        if (target == null || !watched(target.getType())) {
            return;
        }
        String mark = player.getName() + " " + key(target);
        long now = System.currentTimeMillis();
        Long last = seenAt.get(mark);
        if (last != null && now - last < 400L) {
            return;
        }
        seenAt.put(mark, now);
        line("bras " + who(player) + " vise " + place(target) + " " + target.getBlockData().getAsString());
        halves(target, "vise");
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onPlace(BlockPlaceEvent event) {
        Block block = event.getBlockPlaced();
        if (watched(block.getType())) {
            note(block, "pose " + who(event.getPlayer()));
        }
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onBreak(BlockBreakEvent event) {
        Block block = event.getBlock();
        if (watched(block.getType())) {
            note(block, "casse " + who(event.getPlayer()) + " etait " + block.getBlockData().getAsString());
        }
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onPhysics(BlockPhysicsEvent event) {
        Block block = event.getBlock();
        if (!watched(block.getType()) || !nearPlayer(block.getLocation())) {
            return;
        }
        String now = block.getBlockData().getAsString();
        String key = key(block);
        String previous = seen.put(key, now);
        if (previous != null && !previous.equals(now)) {
            line("physique " + place(block) + " " + previous + " -> " + now);
        }
    }

    private void later(Block block, String before, String when) {
        String now = block.getBlockData().getAsString();
        if (!now.equals(before)) {
            line(when + " " + place(block) + " " + before + " -> " + now);
        }
    }

    private void note(Block block, String cause) {
        String data = block.getBlockData().getAsString();
        seen.put(key(block), data);
        line(cause + " " + place(block) + " " + data);
    }

    private void halves(Block block, String cause) {
        if (!(block.getBlockData() instanceof Door door)) {
            return;
        }
        Block other = block.getRelative(door.getHalf() == Bisected.Half.TOP ? BlockFace.DOWN : BlockFace.UP);
        line(cause + " moitie " + place(block) + " " + block.getBlockData().getAsString()
                + " | " + place(other) + " " + other.getType().name().toLowerCase() + " " + other.getBlockData().getAsString());
    }

    private void listen(Player player) {
        try {
            Object handle = player.getClass().getMethod("getHandle").invoke(player);
            Channel channel = findChannel(handle);
            if (channel == null) {
                line("paquets introuvables " + player.getName());
                return;
            }
            if (channel.pipeline().get("mw-trace") != null) {
                return;
            }
            String name = player.getName();
            channel.pipeline().addBefore("packet_handler", "mw-trace", new ChannelDuplexHandler() {
                @Override
                public void channelRead(ChannelHandlerContext ctx, Object msg) throws Exception {
                    String type = msg.getClass().getSimpleName().toLowerCase();
                    if (type.contains("useitem") || type.contains("blockplace")) {
                        String text = String.valueOf(msg).replace('\n', ' ');
                        if (text.length() > 300) {
                            text = text.substring(0, 300);
                        }
                        line("paquet " + name + " " + msg.getClass().getSimpleName() + " " + text);
                    }
                    super.channelRead(ctx, msg);
                }

                @Override
                public void write(ChannelHandlerContext ctx, Object msg, ChannelPromise promise) throws Exception {
                    super.write(ctx, msg, promise);
                }
            });
            line("ecoute paquets " + name);
        } catch (Exception error) {
            line("paquets refuses " + player.getName() + " " + error.getClass().getSimpleName());
        }
    }

    private void forget(Player player) {
        try {
            Object handle = player.getClass().getMethod("getHandle").invoke(player);
            Channel channel = findChannel(handle);
            if (channel != null && channel.pipeline().get("mw-trace") != null) {
                channel.pipeline().remove("mw-trace");
            }
        } catch (Exception ignored) {
        }
    }

    private Channel findChannel(Object start) throws IllegalAccessException {
        IdentityHashMap<Object, Boolean> visited = new IdentityHashMap<>();
        return dig(start, visited, 0);
    }

    private Channel dig(Object current, IdentityHashMap<Object, Boolean> visited, int depth) throws IllegalAccessException {
        if (current == null || depth > 4 || visited.put(current, Boolean.TRUE) != null) {
            return null;
        }
        if (current instanceof Channel channel) {
            return channel;
        }
        String typeName = current.getClass().getName();
        if (typeName.startsWith("java.") || typeName.startsWith("org.bukkit.")) {
            return null;
        }
        Class<?> type = current.getClass();
        while (type != null && !type.getName().startsWith("java.")) {
            for (Field field : type.getDeclaredFields()) {
                if (Modifier.isStatic(field.getModifiers())) {
                    continue;
                }
                field.setAccessible(true);
                Object value = field.get(current);
                if (value instanceof Channel channel) {
                    return channel;
                }
                if (value == null) {
                    continue;
                }
                String name = value.getClass().getName().toLowerCase();
                if (name.contains("connection") || name.contains("network") || name.contains("packet") || name.contains("netty")) {
                    Channel found = dig(value, visited, depth + 1);
                    if (found != null) {
                        return found;
                    }
                }
            }
            type = type.getSuperclass();
        }
        return null;
    }

    private boolean watched(Material type) {
        return Tag.DOORS.isTagged(type) || Tag.TRAPDOORS.isTagged(type) || Tag.FENCE_GATES.isTagged(type)
                || Tag.FENCES.isTagged(type) || Tag.PRESSURE_PLATES.isTagged(type) || Tag.BUTTONS.isTagged(type)
                || type == Material.LEVER || type == Material.COMPOSTER;
    }

    private boolean nearPlayer(Location location) {
        for (Player player : Bukkit.getOnlinePlayers()) {
            if (player.getWorld().equals(location.getWorld()) && player.getLocation().distanceSquared(location) <= 48 * 48) {
                return true;
            }
        }
        return false;
    }

    private String who(Player player) {
        String host = player.getAddress() == null ? "?" : player.getAddress().getAddress().getHostAddress();
        return player.getName() + "@" + host;
    }

    private String place(Block block) {
        return block.getWorld().getName() + " " + block.getX() + " " + block.getY() + " " + block.getZ();
    }

    private String key(Block block) {
        return place(block);
    }

    private void openLog(File file) {
        try {
            if (file.isFile() && file.length() > 2_000_000L) {
                File older = new File(file.getParentFile(), "trace.log.1");
                if (older.isFile() && !older.delete()) {
                    getLogger().warning("ancien journal garde");
                }
                if (!file.renameTo(older)) {
                    getLogger().warning("rotation du journal refusee");
                }
            }
            out = new PrintWriter(new OutputStreamWriter(new FileOutputStream(file, true), StandardCharsets.UTF_8), true);
        } catch (Exception error) {
            getLogger().warning("journal illisible: " + error.getMessage());
        }
    }

    private synchronized void line(String text) {
        if (out == null) {
            return;
        }
        out.println(LocalDateTime.now().format(CLOCK) + " " + text);
    }
}
