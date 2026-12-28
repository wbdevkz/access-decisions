import java.time.Instant;
import java.util.*;
import java.util.concurrent.*;
import java.util.function.IntFunction;
import java.util.stream.IntStream;

public class Demo {
    record Run(List<String> trace, String state) {}

    static Run run(boolean alternate) throws Exception {
        var now=Instant.EPOCH;
        var grants=List.of(new Access.Grant("alice","repo",now.plusSeconds(60),true),
            new Access.Grant("alice","repo",now.plusSeconds(10),false));
        var r=List.of(Access.decide(grants,"alice","other",now),
            Access.decide(grants,"alice","repo",alternate?now.plusSeconds(10):now));
        return new Run(r,r.get(1));
    }

    static void equal(Object expected, Object actual) {
        if (!Objects.equals(expected,actual))
            throw new AssertionError("Expected "+expected+", got "+actual);
    }

    public static void main(String[] args) throws Exception {
        for (boolean alt : List.of(false,true)) {
            var run = run(alt);
            var trace = run.trace();
            equal(List.of("DEFAULT_DENY",alt?"ALLOW":"EXPLICIT_DENY"),trace);
            System.out.println((alt?"Alternate":"Baseline")+" → "+run);
        }
    }
}
